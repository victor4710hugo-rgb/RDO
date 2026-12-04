package services

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/repositories"
)

// SyncService orquestra pull incremental, push offline com detecção de conflitos e resolução humana.
type SyncService struct {
	repo   *repositories.Repository
	rdoSvc *FieldReportService
}

func NewSyncService(repo *repositories.Repository, rdoSvc *FieldReportService) *SyncService {
	return &SyncService{repo: repo, rdoSvc: rdoSvc}
}

// Pull retorna os dados operacionais e conflitos pendentes (filtrando RDOs por since quando informado).
func (s *SyncService) Pull(actorID, role, sinceRaw string) (models.SyncPullResponse, error) {
	var sinceTime time.Time
	hasSince := false
	if trimmed := strings.TrimSpace(sinceRaw); trimmed != "" {
		parsed, err := time.Parse(time.RFC3339, trimmed)
		if err != nil {
			return models.SyncPullResponse{}, validationError("parâmetro since deve estar em RFC3339")
		}
		sinceTime = parsed
		hasSince = true
	}

	operations := NewOperationsService(s.repo)
	projects, err := operations.ListProjectsForActor(actorID, role)
	if err != nil {
		return models.SyncPullResponse{}, err
	}
	workOrders, err := operations.ListWorkOrdersForActor(actorID, role)
	if err != nil {
		return models.SyncPullResponse{}, err
	}
	activities, err := operations.ListActivitiesForActor(actorID, role)
	if err != nil {
		return models.SyncPullResponse{}, err
	}
	teams, err := s.repo.ListTeams()
	if err != nil {
		return models.SyncPullResponse{}, err
	}
	templates, err := s.repo.ListChecklistTemplates()
	if err != nil {
		return models.SyncPullResponse{}, err
	}
	allReports, err := s.repo.ListFieldReports()
	if err != nil {
		return models.SyncPullResponse{}, err
	}
	conflicts, err := s.repo.ListPendingConflicts()
	if err != nil {
		return models.SyncPullResponse{}, err
	}

	reports := make([]models.FieldReport, 0, len(allReports))
	for _, fr := range allReports {
		if !hasSince || fr.UpdatedAt.After(sinceTime) {
			reports = append(reports, fr)
		}
	}

	return models.SyncPullResponse{
		ServerTime:         time.Now().UTC().Truncate(time.Second),
		Projects:           projects,
		WorkOrders:         workOrders,
		Activities:         activities,
		Teams:              teams,
		ChecklistTemplates: templates,
		FieldReports:       reports,
		Conflicts:          conflicts,
	}, nil
}

// Push processa um lote da outbox offline, sem last-write-wins: conflitos são registrados em sync_conflicts.
func (s *SyncService) Push(actorID string, req models.SyncPushRequest) (models.SyncPushResponse, error) {
	deviceID := strings.TrimSpace(req.DeviceID)
	if deviceID != "" {
		if err := s.repo.UpsertDevice(actorID, deviceID, req.DeviceName, req.Platform, req.AppVersion); err != nil {
			return models.SyncPushResponse{}, err
		}
	}

	results := make([]models.SyncPushItemResult, 0, len(req.Items))
	for _, item := range req.Items {
		fr := item.FieldReport
		op := strings.ToLower(strings.TrimSpace(item.Operation))
		if op == "" {
			op = "update"
		}

		saved, err := s.rdoSvc.Upsert(actorID, fr)
		if err == nil {
			_ = s.repo.RecordSyncAttempt("field_report", saved.ID, deviceID, op, "synced", saved.Version, "")
			savedCopy := saved
			results = append(results, models.SyncPushItemResult{
				EntityID:     saved.ID,
				Status:       "synced",
				ServerReport: &savedCopy,
			})
			continue
		}

		if errors.Is(err, repositories.ErrVersionConflict) || errors.Is(err, repositories.ErrFieldReportLocked) {
			serverReport, getErr := s.repo.GetFieldReportByID(fr.ID)
			clientJSON, _ := json.Marshal(fr)
			serverJSON, _ := json.Marshal(serverReport)
			serverVer := serverReport.Version
			if getErr != nil {
				serverVer = 1
			}
			conflict, _ := s.repo.CreateSyncConflict(
				"field_report", fr.ID, deviceID, serverVer, max(1, fr.Version),
				string(clientJSON), string(serverJSON),
			)
			_ = s.repo.RecordSyncAttempt("field_report", fr.ID, deviceID, op, "conflict", max(1, fr.Version), err.Error())
			var srvPtr *models.FieldReport
			if getErr == nil {
				srvCopy := serverReport
				srvPtr = &srvCopy
			}
			results = append(results, models.SyncPushItemResult{
				EntityID:     fr.ID,
				Status:       "conflict",
				Error:        err.Error(),
				ConflictID:   conflict.ID,
				ServerReport: srvPtr,
			})
			continue
		}

		_ = s.repo.RecordSyncAttempt("field_report", fr.ID, deviceID, op, "error", max(1, fr.Version), err.Error())
		results = append(results, models.SyncPushItemResult{
			EntityID: fr.ID,
			Status:   "error",
			Error:    err.Error(),
		})
	}

	return models.SyncPushResponse{
		ServerTime: time.Now().UTC().Truncate(time.Second),
		Results:    results,
	}, nil
}

// ListConflicts devolve os conflitos de sincronização pendentes de revisão humana.
func (s *SyncService) ListConflicts() ([]models.SyncConflict, error) {
	return s.repo.ListPendingConflicts()
}

// ResolveConflict aplica decisão humana explícita (keep_server ou apply_client) e grava auditoria.
func (s *SyncService) ResolveConflict(actorID, conflictID string, in models.ResolveConflictInput) (models.SyncConflict, error) {
	resolution := strings.ToLower(strings.TrimSpace(in.Resolution))
	if resolution != "keep_server" && resolution != "apply_client" {
		return models.SyncConflict{}, validationError("resolução permitida: keep_server ou apply_client")
	}

	conflict, err := s.repo.GetSyncConflictByID(strings.TrimSpace(conflictID))
	if err != nil {
		return models.SyncConflict{}, err
	}
	if conflict.Status != "pending" {
		return models.SyncConflict{}, repositories.ErrConflictAlreadyResolved
	}

	if resolution == "apply_client" && conflict.EntityType == "field_report" {
		var clientReport models.FieldReport
		if err := json.Unmarshal([]byte(conflict.ClientPayload), &clientReport); err != nil {
			return models.SyncConflict{}, validationError("payload do cliente corrompido")
		}
		serverReport, err := s.repo.GetFieldReportByID(conflict.EntityID)
		if err != nil {
			return models.SyncConflict{}, err
		}
		clientReport.Version = serverReport.Version
		if _, err := s.rdoSvc.Upsert(actorID, clientReport); err != nil {
			return models.SyncConflict{}, err
		}
	}

	return s.repo.MarkConflictResolved(conflict.ID, actorID, resolution)
}
