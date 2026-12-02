package repositories

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

var (
	ErrConflictNotFound        = errors.New("conflito de sincronização não encontrado")
	ErrConflictAlreadyResolved = errors.New("este conflito já foi resolvido")
)

// UpsertDevice registra ou atualiza o último contato do dispositivo no banco.
func (r *Repository) UpsertDevice(userID, deviceID, name, platform, appVersion string) error {
	if deviceID == "" || userID == "" {
		return nil
	}
	switch platform {
	case "android", "ios", "desktop":
	default:
		platform = "desktop"
	}
	_, nowStr := formatUTCNow()
	_, err := r.db.Exec(`
		INSERT INTO devices (id, user_id, device_name, platform, app_version, last_seen_at, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, 'active', ?)
		ON CONFLICT(id) DO UPDATE SET
			device_name = excluded.device_name,
			platform = excluded.platform,
			app_version = excluded.app_version,
			last_seen_at = excluded.last_seen_at
	`, deviceID, userID, nullableStr(name), platform, nullableStr(appVersion), nowStr, nowStr)
	if err != nil {
		return fmt.Errorf("registrar dispositivo: %w", err)
	}
	return nil
}

// RecordSyncAttempt registra uma tentativa de sincronização na tabela sync_records.
func (r *Repository) RecordSyncAttempt(entityType, entityID, deviceID, operation, status string, version int, lastErr string) error {
	switch operation {
	case "create", "update", "delete":
	default:
		operation = "update"
	}
	if version < 1 {
		version = 1
	}
	_, nowStr := formatUTCNow()
	var syncedAt any
	if status == "synced" {
		syncedAt = nowStr
	}
	_, err := r.db.Exec(`
		INSERT INTO sync_records (
			id, entity_type, entity_id, device_id, operation, status,
			record_version, attempts, last_error, synced_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, 1, ?, ?, ?, ?)
	`, uuid.NewString(), entityType, entityID, nullableStr(deviceID), operation, status,
		version, nullableStr(lastErr), syncedAt, nowStr, nowStr)
	return err
}

// CreateSyncConflict grava um conflito pendente preservando o payload do cliente e do servidor.
func (r *Repository) CreateSyncConflict(
	entityType, entityID, deviceID string,
	serverVersion, clientVersion int,
	clientPayload, serverPayload string,
) (models.SyncConflict, error) {
	_, nowStr := formatUTCNow()
	c := models.SyncConflict{
		ID:            uuid.NewString(),
		EntityType:    entityType,
		EntityID:      entityID,
		ServerVersion: serverVersion,
		ClientVersion: clientVersion,
		ClientPayload: clientPayload,
		ServerPayload: serverPayload,
		Status:        "pending",
		CreatedAt:     nowStr,
	}
	if deviceID != "" {
		c.DeviceID = &deviceID
	}
	_, err := r.db.Exec(`
		INSERT INTO sync_conflicts (
			id, entity_type, entity_id, device_id, server_version, client_version,
			client_payload, server_payload, status, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'pending', ?)
	`, c.ID, c.EntityType, c.EntityID, nullableStr(deviceID), c.ServerVersion, c.ClientVersion,
		c.ClientPayload, c.ServerPayload, nowStr)
	if err != nil {
		return c, fmt.Errorf("registrar conflito de sync: %w", err)
	}
	return c, nil
}

const syncConflictSelect = `
	SELECT
		id, entity_type, entity_id, device_id, server_version, client_version,
		client_payload, server_payload, status, resolution, resolved_by_user_id, resolved_at, created_at
	FROM sync_conflicts
`

func scanSyncConflict(scanner interface{ Scan(...any) error }) (models.SyncConflict, error) {
	var c models.SyncConflict
	err := scanner.Scan(
		&c.ID, &c.EntityType, &c.EntityID, &c.DeviceID, &c.ServerVersion, &c.ClientVersion,
		&c.ClientPayload, &c.ServerPayload, &c.Status, &c.Resolution,
		&c.ResolvedByUserID, &c.ResolvedAt, &c.CreatedAt,
	)
	return c, err
}

// ListPendingConflicts retorna todos os conflitos pendentes ordenados do mais recente ao mais antigo.
func (r *Repository) ListPendingConflicts() ([]models.SyncConflict, error) {
	rows, err := r.db.Query(syncConflictSelect + ` WHERE status = 'pending' ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("listar conflitos de sync: %w", err)
	}
	defer rows.Close()

	list := make([]models.SyncConflict, 0)
	for rows.Next() {
		c, err := scanSyncConflict(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

// GetSyncConflictByID busca um conflito pelo identificador.
func (r *Repository) GetSyncConflictByID(id string) (models.SyncConflict, error) {
	c, err := scanSyncConflict(r.db.QueryRow(syncConflictSelect+` WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return c, ErrConflictNotFound
	}
	return c, err
}

// MarkConflictResolved marca um conflito como resolvido e grava auditoria em audit_logs.
func (r *Repository) MarkConflictResolved(conflictID, actorID, resolution string) (models.SyncConflict, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return models.SyncConflict{}, err
	}
	defer tx.Rollback()

	_, nowStr := formatUTCNow()
	res, err := tx.Exec(`
		UPDATE sync_conflicts
		SET status = 'resolved', resolution = ?, resolved_by_user_id = ?, resolved_at = ?
		WHERE id = ? AND status = 'pending'
	`, resolution, nullableStr(actorID), nowStr, conflictID)
	if err != nil {
		return models.SyncConflict{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return models.SyncConflict{}, ErrConflictAlreadyResolved
	}
	if err := recordEntityAudit(tx, actorID, "sync_conflict", conflictID, "update", nil, map[string]string{"resolution": resolution}, nowStr); err != nil {
		return models.SyncConflict{}, err
	}
	if err := tx.Commit(); err != nil {
		return models.SyncConflict{}, err
	}
	return r.GetSyncConflictByID(conflictID)
}
