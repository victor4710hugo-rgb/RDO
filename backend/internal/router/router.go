package router

import (
	"net/http"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/handlers"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/repositories"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/services"
)

// New monta o roteador da API.
// Rotas públicas: GET /api/v1/health e POST /api/v1/auth/login.
// Todas as demais exigem JWT válido (auth.RequireAuth) + permissões do papel.
func New(repo *repositories.Repository) (*http.ServeMux, error) {
	mux := http.NewServeMux()

	authSvc, err := services.NewAuthService(repo)
	if err != nil {
		return nil, err
	}

	auth := handlers.NewAuthHandler(authSvc)
	operations := handlers.NewOperationsHandler(services.NewOperationsService(repo))
	rdoSvc := services.NewFieldReportService(repo)
	fieldReports := handlers.NewFieldReportsHandler(rdoSvc)
	users := handlers.NewUsersHandler(services.NewUserService(repo))
	workers := handlers.NewWorkersHandler(services.NewWorkerService(repo))
	orgTeam := handlers.NewOrgTeamHandler(services.NewOrgTeamService(repo))
	dashboard := handlers.NewDashboardHandler(services.NewDashboardService(repo))
	assignments := handlers.NewAssignmentsHandler(services.NewAssignmentService(repo))
	roles := handlers.NewRolesHandler(services.NewRoleService(repo))
	sync := handlers.NewSyncHandler(services.NewSyncService(repo, rdoSvc))

	onlyAdmin := auth.RequireRole("admin")
	manageUsers := auth.RequirePermission("users.manage")
	readProjects := auth.RequirePermission("projects.read")
	writeProjects := auth.RequirePermission("projects.write")
	writeWorkOrders := auth.RequirePermission("work_orders.write")
	writeActivities := auth.RequirePermission("activities.write")

	// Rotas públicas
	mux.HandleFunc("GET /api/v1/health", handlers.Health)
	mux.HandleFunc("POST /api/v1/auth/login", auth.Login)

	// Sessão (qualquer usuário autenticado)
	mux.HandleFunc("GET /api/v1/auth/me", auth.RequireAuth(auth.Me))
	mux.HandleFunc("GET /api/v1/dashboard/health-ratios", auth.RequireAuth(dashboard.HealthRatios))

	// Gerenciador de papéis e permissões (exclusivo admin)
	mux.HandleFunc("GET /api/v1/permissions", onlyAdmin(roles.ListPermissions))
	mux.HandleFunc("GET /api/v1/roles", onlyAdmin(roles.List))
	mux.HandleFunc("GET /api/v1/roles/{id}", onlyAdmin(roles.GetByID))
	mux.HandleFunc("POST /api/v1/roles", onlyAdmin(roles.Create))
	mux.HandleFunc("PUT /api/v1/roles/{id}", onlyAdmin(roles.Update))
	mux.HandleFunc("DELETE /api/v1/roles/{id}", onlyAdmin(roles.Delete))

	// Gestão de usuários (permissão users.manage; padrão admin)
	mux.HandleFunc("GET /api/v1/users", manageUsers(users.List))
	mux.HandleFunc("GET /api/v1/users/{id}", manageUsers(users.GetByID))
	mux.HandleFunc("POST /api/v1/users", manageUsers(users.Create))
	mux.HandleFunc("PUT /api/v1/users/{id}", manageUsers(users.Update))
	mux.HandleFunc("DELETE /api/v1/users/{id}", manageUsers(users.Delete))

	// Vínculo explícito entre trabalhador e conta, restrito à gerência.
	mux.HandleFunc("PATCH /api/v1/workers/{id}/user-link", auth.RequireRole("admin", "gerente")(workers.LinkUser))

	// Empresas, pessoas e equipes operacionais
	mux.HandleFunc("GET /api/v1/organizations", readProjects(orgTeam.ListOrganizations))
	mux.HandleFunc("POST /api/v1/organizations", writeProjects(orgTeam.CreateOrganization))
	mux.HandleFunc("PUT /api/v1/organizations/{id}", writeProjects(orgTeam.UpdateOrganization))
	mux.HandleFunc("GET /api/v1/workers", readProjects(workers.List))
	mux.HandleFunc("GET /api/v1/workers/{id}", readProjects(workers.GetByID))
	mux.HandleFunc("POST /api/v1/workers", writeProjects(workers.Create))
	mux.HandleFunc("PUT /api/v1/workers/{id}", writeProjects(workers.Update))
	mux.HandleFunc("DELETE /api/v1/workers/{id}", writeProjects(workers.Delete))
	mux.HandleFunc("POST /api/v1/teams", writeProjects(orgTeam.CreateTeam))
	mux.HandleFunc("PUT /api/v1/teams/{id}", writeProjects(orgTeam.UpdateTeam))
	mux.HandleFunc("DELETE /api/v1/teams/{id}", writeProjects(orgTeam.DeleteTeam))
	mux.HandleFunc("GET /api/v1/teams/{id}/members", readProjects(orgTeam.ListTeamMembers))
	mux.HandleFunc("POST /api/v1/teams/{id}/members", writeProjects(orgTeam.AddTeamMember))
	mux.HandleFunc("PATCH /api/v1/teams/{id}/members/{memberId}/close", writeProjects(orgTeam.CloseTeamMember))

	// Clientes e Projetos
	mux.HandleFunc("GET /api/v1/clients", auth.RequirePermission("projects.read")(operations.Clients))
	mux.HandleFunc("POST /api/v1/clients", writeProjects(operations.CreateClient))
	mux.HandleFunc("GET /api/v1/projects", auth.RequirePermission("projects.read")(operations.Projects))
	mux.HandleFunc("POST /api/v1/projects", writeProjects(operations.CreateProject))
	mux.HandleFunc("PUT /api/v1/projects/{id}", writeProjects(operations.UpdateProject))
	mux.HandleFunc("DELETE /api/v1/projects/{id}", writeProjects(operations.DeleteProject))

	// Ordens de Serviço
	mux.HandleFunc("GET /api/v1/work-orders", auth.RequirePermission("work_orders.read")(operations.WorkOrders))
	mux.HandleFunc("POST /api/v1/work-orders", writeWorkOrders(operations.CreateWorkOrder))
	mux.HandleFunc("PUT /api/v1/work-orders/{id}", writeWorkOrders(operations.UpdateWorkOrder))
	mux.HandleFunc("DELETE /api/v1/work-orders/{id}", writeWorkOrders(operations.DeleteWorkOrder))
	// Alocações e Colíder em Ordens de Serviço
	mux.HandleFunc("GET /api/v1/work-orders/{id}/assignments", auth.RequirePermission("work_orders.read")(assignments.ListWorkOrderAssignments))
	mux.HandleFunc("POST /api/v1/work-orders/{id}/assignments", writeWorkOrders(assignments.CreateWorkOrderAssignment))
	mux.HandleFunc("PATCH /api/v1/work-orders/{id}/assignments/{assignmentId}/extend", writeWorkOrders(assignments.ExtendWorkOrderAssignment))
	mux.HandleFunc("PATCH /api/v1/work-orders/{id}/assignments/{assignmentId}/close", writeWorkOrders(assignments.CloseWorkOrderAssignment))

	// Atividades
	mux.HandleFunc("GET /api/v1/activities", auth.RequirePermission("activities.read")(operations.Activities))
	mux.HandleFunc("POST /api/v1/activities", writeActivities(operations.CreateActivity))
	mux.HandleFunc("PUT /api/v1/activities/{id}", writeActivities(operations.UpdateActivity))
	mux.HandleFunc("DELETE /api/v1/activities/{id}", writeActivities(operations.DeleteActivity))
	// Alocações e Colíder em Atividades
	mux.HandleFunc("GET /api/v1/activities/{id}/assignments", auth.RequirePermission("activities.read")(assignments.ListActivityAssignments))
	mux.HandleFunc("POST /api/v1/activities/{id}/assignments", writeActivities(assignments.CreateActivityAssignment))
	mux.HandleFunc("PATCH /api/v1/activities/{id}/assignments/{assignmentId}/extend", writeActivities(assignments.ExtendActivityAssignment))
	mux.HandleFunc("PATCH /api/v1/activities/{id}/assignments/{assignmentId}/close", writeActivities(assignments.CloseActivityAssignment))

	// Catálogos, RDO e Sync
	mux.HandleFunc("GET /api/v1/teams", auth.RequirePermission("rdo.read")(operations.Teams))
	mux.HandleFunc("GET /api/v1/checklist-templates", auth.RequirePermission("rdo.read")(operations.ChecklistTemplates))
	mux.HandleFunc("GET /api/v1/field-reports", auth.RequirePermission("rdo.read")(fieldReports.List))
	mux.HandleFunc("GET /api/v1/field-reports/{id}", auth.RequirePermission("rdo.read")(fieldReports.GetByID))
	mux.HandleFunc("POST /api/v1/field-reports", auth.RequirePermission("rdo.write")(fieldReports.Upsert))
	mux.HandleFunc("POST /api/v1/field-reports/{id}/status", auth.RequireAuth(fieldReports.TransitionStatus))
	mux.HandleFunc("GET /api/v1/sync/pull", auth.RequirePermission("sync.pull")(sync.Pull))
	mux.HandleFunc("POST /api/v1/sync/push", auth.RequirePermission("sync.push")(sync.Push))
	mux.HandleFunc("GET /api/v1/sync/conflicts", auth.RequirePermission("rdo.read")(sync.Conflicts))
	mux.HandleFunc("POST /api/v1/sync/conflicts/{id}/resolve", auth.RequirePermission("rdo.write")(sync.ResolveConflict))

	return mux, nil
}
