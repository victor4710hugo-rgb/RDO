package services

import (
	"errors"
	"strings"
	"time"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/repositories"
)

func isValidFieldReportStatus(status string) bool {
	switch status {
	case "", "draft", "submitted", "approved", "rejected", "closed":
		return true
	default:
		return false
	}
}

func isValidMachineCondition(cond string) bool {
	switch cond {
	case "", "operational", "partially_operational", "blocked":
		return true
	default:
		return false
	}
}

// FieldReportService concentra as regras de validação e ciclo de vida do RDO.
type FieldReportService struct {
	repo *repositories.Repository
}

// NewFieldReportService instancia o serviço de RDO com o repositório injetado.
func NewFieldReportService(repo *repositories.Repository) *FieldReportService {
	return &FieldReportService{repo: repo}
}

// List retorna todos os RDOs persistidos.
func (s *FieldReportService) List() ([]models.FieldReport, error) {
	return s.repo.ListFieldReports()
}

// GetByID retorna o RDO completo com todas as relações.
func (s *FieldReportService) GetByID(id string) (models.FieldReport, error) {
	return s.repo.GetFieldReportByID(strings.TrimSpace(id))
}

func validateReportRelations(report *models.FieldReport) error {
	for i := range report.Teams {
		t := &report.Teams[i]
		if strings.TrimSpace(t.TeamID) == "" {
			return validationError("equipe do RDO é obrigatória")
		}
		if t.WorkforceMode == "" {
			t.WorkforceMode = "aggregate"
		}
		if t.WorkforceMode != "aggregate" && t.WorkforceMode != "individual" {
			return validationError("modo de efetivo inválido (use aggregate ou individual)")
		}
		if t.WorkforceMode == "aggregate" && (t.WorkersCount == nil || *t.WorkersCount < 0) {
			return validationError("workers_count >= 0 é obrigatório no modo aggregate")
		}
		if t.WorkforceMode == "individual" && t.WorkersCount != nil {
			return validationError("workers_count deve ser nulo no modo individual")
		}
	}
	for i := range report.Activities {
		a := &report.Activities[i]
		if strings.TrimSpace(a.ActivityID) == "" {
			return validationError("activity_id é obrigatório no lançamento de atividade")
		}
		if a.Status == "" {
			a.Status = "in_progress"
		}
		switch a.Status {
		case "not_started", "in_progress", "blocked", "completed":
		default:
			return validationError("status de atividade no RDO inválido")
		}
		if a.ActualProgress != nil && (*a.ActualProgress < 0 || *a.ActualProgress > 100) {
			return validationError("avanço real da atividade deve estar entre 0 e 100")
		}
	}
	for i := range report.Occurrences {
		o := &report.Occurrences[i]
		o.Title = strings.TrimSpace(o.Title)
		o.Description = strings.TrimSpace(o.Description)
		o.OccurrenceType = strings.TrimSpace(o.OccurrenceType)
		if o.Title == "" || o.Description == "" || o.OccurrenceType == "" {
			return validationError("ocorrência requer título, tipo e descrição")
		}
		switch o.Severity {
		case "low", "medium", "high", "critical":
		default:
			return validationError("severidade da ocorrência inválida")
		}
	}
	if report.Checklist != nil && report.Checklist.TemplateID != "" {
		for _, ans := range report.Checklist.Answers {
			switch ans.Answer {
			case "compliant", "non_compliant", "not_applicable", "not_checked":
			default:
				return validationError("resposta de checklist inválida")
			}
		}
	}
	return nil
}

// Upsert normaliza e valida cabeçalho, relações e escopo operacional (`report_date`)
// antes de persistir em transação.
func (s *FieldReportService) Upsert(actorID string, report models.FieldReport) (models.FieldReport, error) {
	report.ID = strings.TrimSpace(report.ID)
	report.ProjectID = strings.TrimSpace(report.ProjectID)
	report.ReportNumber = strings.TrimSpace(report.ReportNumber)
	report.ReportDate = strings.TrimSpace(report.ReportDate)
	report.Status = strings.TrimSpace(report.Status)
	report.MachineCondition = strings.TrimSpace(report.MachineCondition)

	if report.ID == "" {
		return report, validationError("id do RDO é obrigatório")
	}
	if report.ProjectID == "" {
		return report, validationError("id do projeto é obrigatório")
	}
	if report.ReportNumber == "" {
		return report, validationError("número do RDO é obrigatório")
	}
	if report.ReportDate == "" {
		return report, validationError("data do RDO é obrigatória")
	}
	if _, err := time.Parse("2006-01-02", report.ReportDate); err != nil {
		return report, validationError("data do RDO deve estar no formato YYYY-MM-DD")
	}
	if !isValidFieldReportStatus(report.Status) {
		return report, validationError("status do RDO inválido")
	}
	if !isValidMachineCondition(report.MachineCondition) {
		return report, validationError("condição da máquina inválida")
	}

	hasStructuredContent := len(report.WorkOrders) > 0 || len(report.Teams) > 0 ||
		len(report.Activities) > 0 || len(report.Occurrences) > 0 ||
		report.Checklist != nil || strings.TrimSpace(report.GeneralNotes) != "" ||
		strings.TrimSpace(report.WeatherCondition) != ""
	hasPayload := report.Payload != nil && strings.TrimSpace(*report.Payload) != ""
	if !hasPayload && !hasStructuredContent {
		return report, validationError("informe payload ou dados operacionais do RDO")
	}
	if err := validateReportRelations(&report); err != nil {
		return report, err
	}

	// Valida escopo operacional e tolerância offline de prazo usando `report.ReportDate`.
	activityIDs := make([]string, 0, len(report.Activities))
	for _, a := range report.Activities {
		activityIDs = append(activityIDs, strings.TrimSpace(a.ActivityID))
	}
	if err := s.repo.ValidateWorkerReportScope(actorID, report.ProjectID, report.ReportDate, activityIDs); err != nil {
		switch {
		case errors.Is(err, repositories.ErrActivityOutOfScope):
			return report, forbiddenError(err.Error())
		case errors.Is(err, repositories.ErrTargetClosedForUpdates):
			return report, validationError(err.Error())
		default:
			return report, err
		}
	}

	return s.repo.UpsertFieldReport(actorID, report)
}

// TransitionStatus valida a matriz de estados e as permissões (rdo.write vs rdo.approve).
func (s *FieldReportService) TransitionStatus(actorID string, canWrite, canApprove bool, id string, in models.FieldReportStatusInput) (models.FieldReport, error) {
	next := strings.ToLower(strings.TrimSpace(in.Status))
	if in.Version < 1 {
		return models.FieldReport{}, validationError("versão atual do RDO é obrigatória")
	}

	current, err := s.repo.GetFieldReportByID(strings.TrimSpace(id))
	if err != nil {
		return models.FieldReport{}, err
	}
	if current.Status == "closed" {
		return models.FieldReport{}, repositories.ErrFieldReportLocked
	}

	var allowed bool
	var needsApprove bool
	switch current.Status {
	case "draft":
		allowed = next == "submitted"
	case "submitted":
		allowed = next == "approved" || next == "rejected"
		needsApprove = true
	case "rejected":
		allowed = next == "draft" || next == "submitted"
	case "approved":
		allowed = next == "closed"
		needsApprove = true
	}

	if !allowed {
		return models.FieldReport{}, validationError("transição de status não permitida a partir de " + current.Status)
	}
	if needsApprove && !canApprove {
		return models.FieldReport{}, forbiddenError("permissão rdo.approve necessária para aprovar, rejeitar ou fechar RDO")
	}
	if !needsApprove && !canWrite {
		return models.FieldReport{}, forbiddenError("permissão rdo.write necessária para enviar ou reabrir rascunho")
	}

	return s.repo.TransitionFieldReportStatus(actorID, current.ID, in.Version, next, strings.TrimSpace(in.Reason))
}
