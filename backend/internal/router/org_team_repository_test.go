package router_test

import (
	"errors"
	"testing"
	"time"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/repositories"
)

func TestOrganizationTeamAndMembershipRepositories(t *testing.T) {
	_, _, repo, actorID, _, _ := setupTestRouterWithDB(t)
	org, err := repo.CreateOrganization(actorID, models.Organization{
		Name: "Empresa própria", OrganizationType: "internal", Status: "active",
	})
	if err != nil {
		t.Fatal(err)
	}
	org.Name = "Empresa atualizada"
	updatedOrg, err := repo.UpdateOrganization(actorID, org)
	if err != nil || updatedOrg.Name != org.Name {
		t.Fatalf("atualizar organização: %+v, %v", updatedOrg, err)
	}

	team, err := repo.CreateTeam(actorID, models.Team{
		OrganizationID: &org.ID, Name: "Equipe A", TeamType: "internal", Status: "active",
	})
	if err != nil {
		t.Fatal(err)
	}
	teams, err := repo.ListTeams()
	if err != nil || len(teams) != 1 || teams[0].OrganizationID == nil ||
		*teams[0].OrganizationID != org.ID {
		t.Fatalf("organização da equipe não foi retornada: %+v (%v)", teams, err)
	}
	missingOrg := "missing-org"
	if _, err := repo.CreateTeam(actorID, models.Team{
		OrganizationID: &missingOrg, Name: "Inválida", TeamType: "internal",
	}); !errors.Is(err, repositories.ErrInvalidOperationRef) {
		t.Fatalf("FK de organização inválida: %v", err)
	}

	worker, err := repo.CreateWorker(actorID, models.Worker{
		OrganizationID: &org.ID, Name: "Pessoa A", WorkerType: "internal",
	})
	if err != nil {
		t.Fatal(err)
	}
	startDate := time.Now().UTC().Format("2006-01-02")
	member, err := repo.AddTeamMember(actorID, team.ID, worker.ID, "executor", startDate)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.AddTeamMember(actorID, team.ID, worker.ID, "executor", startDate); !errors.Is(err, repositories.ErrMemberAlreadyActive) {
		t.Fatalf("vínculo ativo duplicado: %v", err)
	}
	yesterday := time.Now().UTC().AddDate(0, 0, -1).Format("2006-01-02")
	if err := repo.CloseTeamMember(actorID, team.ID, member.ID, yesterday); !errors.Is(err, repositories.ErrInvalidTeamMemberPeriod) {
		t.Fatalf("data anterior ao início deve ser rejeitada: %v", err)
	}
	if err := repo.CloseTeamMember(actorID, team.ID, member.ID, startDate); err != nil {
		t.Fatal(err)
	}
	members, err := repo.ListTeamMembers(team.ID)
	if err != nil || len(members) != 1 || members[0].EndDate == nil || *members[0].EndDate != startDate {
		t.Fatalf("histórico do membro não foi preservado: %+v (%v)", members, err)
	}
}
