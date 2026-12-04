package services

import (
	"strings"
	"time"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/repositories"
)

// OrgTeamService concentra regras de organizações, equipes e composição de equipes.
type OrgTeamService struct {
	repo *repositories.Repository
}

func NewOrgTeamService(repo *repositories.Repository) *OrgTeamService {
	return &OrgTeamService{repo: repo}
}

func (s *OrgTeamService) ListOrganizations() ([]models.Organization, error) {
	return s.repo.ListOrganizations()
}

func (s *OrgTeamService) CreateOrganization(actorID string, input models.OrganizationInput) (models.Organization, error) {
	org, err := normalizeOrganizationInput(input)
	if err != nil {
		return models.Organization{}, err
	}
	return s.repo.CreateOrganization(actorID, org)
}

func (s *OrgTeamService) UpdateOrganization(actorID, id string, input models.OrganizationInput) (models.Organization, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return models.Organization{}, validationError("id da organização é obrigatório")
	}
	org, err := normalizeOrganizationInput(input)
	if err != nil {
		return models.Organization{}, err
	}
	org.ID = id
	return s.repo.UpdateOrganization(actorID, org)
}

func (s *OrgTeamService) CreateTeam(actorID string, input models.TeamInput) (models.Team, error) {
	team, err := normalizeTeamInput(input)
	if err != nil {
		return models.Team{}, err
	}
	return s.repo.CreateTeam(actorID, team)
}

func (s *OrgTeamService) UpdateTeam(actorID, id string, input models.TeamInput) (models.Team, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return models.Team{}, validationError("id da equipe é obrigatório")
	}
	team, err := normalizeTeamInput(input)
	if err != nil {
		return models.Team{}, err
	}
	team.ID = id
	return s.repo.UpdateTeam(actorID, team)
}

func (s *OrgTeamService) DeleteTeam(actorID, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return validationError("id da equipe é obrigatório")
	}
	return s.repo.DeleteTeam(actorID, id)
}

func (s *OrgTeamService) ListTeamMembers(teamID string) ([]models.TeamMember, error) {
	teamID = strings.TrimSpace(teamID)
	if teamID == "" {
		return nil, validationError("id da equipe é obrigatório")
	}
	return s.repo.ListTeamMembers(teamID)
}

func (s *OrgTeamService) AddTeamMember(actorID, teamID string, input models.TeamMemberInput) (models.TeamMember, error) {
	teamID, workerID := strings.TrimSpace(teamID), strings.TrimSpace(input.WorkerID)
	if teamID == "" || workerID == "" {
		return models.TeamMember{}, validationError("equipe e pessoa são obrigatórias")
	}
	startDate := strings.TrimSpace(input.StartDate)
	if startDate == "" {
		startDate = time.Now().UTC().Format("2006-01-02")
	} else {
		var err error
		startDate, err = normalizeFlexibleDate(startDate)
		if err != nil {
			return models.TeamMember{}, validationError("start_date deve usar YYYY-MM-DD ou DD/MM/AAAA")
		}
	}
	return s.repo.AddTeamMember(actorID, teamID, workerID, strings.TrimSpace(input.MemberRole), startDate)
}

func (s *OrgTeamService) CloseTeamMember(
	actorID, teamID, memberID string,
	input models.CloseTeamMemberInput,
) error {
	teamID, memberID = strings.TrimSpace(teamID), strings.TrimSpace(memberID)
	if teamID == "" || memberID == "" {
		return validationError("equipe e vínculo são obrigatórios")
	}
	endDate := strings.TrimSpace(input.EndDate)
	if endDate == "" {
		endDate = time.Now().UTC().Format("2006-01-02")
	} else {
		var err error
		endDate, err = normalizeFlexibleDate(endDate)
		if err != nil {
			return validationError("end_date deve usar YYYY-MM-DD ou DD/MM/AAAA")
		}
	}
	return s.repo.CloseTeamMember(actorID, teamID, memberID, endDate)
}

func normalizeOrganizationInput(input models.OrganizationInput) (models.Organization, error) {
	org := models.Organization{
		Name:             strings.TrimSpace(input.Name),
		Document:         strings.TrimSpace(input.Document),
		OrganizationType: strings.ToLower(strings.TrimSpace(input.OrganizationType)),
		Email:            strings.ToLower(strings.TrimSpace(input.Email)),
		Phone:            strings.TrimSpace(input.Phone),
		Status:           strings.ToLower(strings.TrimSpace(input.Status)),
	}
	if org.Status == "" {
		org.Status = "active"
	}
	if org.Name == "" {
		return org, validationError("nome da empresa é obrigatório")
	}
	if org.OrganizationType != "internal" && org.OrganizationType != "contractor" {
		return org, validationError("tipo da empresa permitido: internal ou contractor")
	}
	if org.Status != "active" && org.Status != "inactive" {
		return org, validationError("status permitido: active ou inactive")
	}
	return org, nil
}

func normalizeTeamInput(input models.TeamInput) (models.Team, error) {
	team := models.Team{
		Name:        strings.TrimSpace(input.Name),
		TeamType:    strings.ToLower(strings.TrimSpace(input.TeamType)),
		Description: strings.TrimSpace(input.Description),
		Status:      strings.ToLower(strings.TrimSpace(input.Status)),
	}
	if input.OrganizationID != nil && strings.TrimSpace(*input.OrganizationID) != "" {
		orgID := strings.TrimSpace(*input.OrganizationID)
		team.OrganizationID = &orgID
	}
	if team.Status == "" {
		team.Status = "active"
	}
	if team.Name == "" {
		return team, validationError("nome da equipe é obrigatório")
	}
	if team.TeamType != "internal" && team.TeamType != "contractor" {
		return team, validationError("tipo da equipe permitido: internal ou contractor")
	}
	if team.Status != "active" && team.Status != "inactive" {
		return team, validationError("status permitido: active ou inactive")
	}
	return team, nil
}
