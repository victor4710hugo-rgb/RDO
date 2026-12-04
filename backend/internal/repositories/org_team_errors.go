package repositories

import "errors"

var (
	ErrOrgNotFound             = errors.New("organização não encontrada")
	ErrTeamMemberNotFound      = errors.New("vínculo de membro na equipe não encontrado")
	ErrMemberAlreadyActive     = errors.New("esta pessoa já possui vínculo ativo nesta equipe")
	ErrInvalidTeamMemberPeriod = errors.New("data de encerramento anterior ao início do vínculo")
)
