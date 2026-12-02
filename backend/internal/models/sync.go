package models

import "time"

// SyncConflict representa um conflito detectado no envio offline (sem last-write-wins).
type SyncConflict struct {
	ID               string  `json:"id"`
	EntityType       string  `json:"entity_type"`
	EntityID         string  `json:"entity_id"`
	DeviceID         *string `json:"device_id,omitempty"`
	ServerVersion    int     `json:"server_version"`
	ClientVersion    int     `json:"client_version"`
	ClientPayload    string  `json:"client_payload"`
	ServerPayload    string  `json:"server_payload"`
	Status           string  `json:"status"`
	Resolution       *string `json:"resolution,omitempty"`
	ResolvedByUserID *string `json:"resolved_by_user_id,omitempty"`
	ResolvedAt       *string `json:"resolved_at,omitempty"`
	CreatedAt        string  `json:"created_at"`
}

// SyncPullResponse retorna o snapshot incremental/inicial para cache offline no dispositivo.
type SyncPullResponse struct {
	ServerTime         time.Time           `json:"server_time"`
	Projects           []Project           `json:"projects"`
	WorkOrders         []WorkOrder         `json:"work_orders"`
	Activities         []Activity          `json:"activities"`
	Teams              []Team              `json:"teams"`
	ChecklistTemplates []ChecklistTemplate `json:"checklist_templates"`
	FieldReports       []FieldReport       `json:"field_reports"`
	Conflicts          []SyncConflict      `json:"conflicts"`
}

// SyncPushItem representa um registro local na fila (outbox) do dispositivo.
type SyncPushItem struct {
	Operation   string      `json:"operation"`
	FieldReport FieldReport `json:"field_report"`
}

// SyncPushRequest é o lote enviado por POST /api/v1/sync/push.
type SyncPushRequest struct {
	DeviceID   string         `json:"device_id"`
	DeviceName string         `json:"device_name,omitempty"`
	Platform   string         `json:"platform,omitempty"`
	AppVersion string         `json:"app_version,omitempty"`
	Items      []SyncPushItem `json:"items"`
}

// SyncPushItemResult informa o resultado individual de cada item enviado.
type SyncPushItemResult struct {
	EntityID     string       `json:"entity_id"`
	Status       string       `json:"status"`
	Error        string       `json:"error,omitempty"`
	ConflictID   string       `json:"conflict_id,omitempty"`
	ServerReport *FieldReport `json:"server_report,omitempty"`
}

// SyncPushResponse devolve a confirmação por item após POST /api/v1/sync/push.
type SyncPushResponse struct {
	ServerTime time.Time            `json:"server_time"`
	Results    []SyncPushItemResult `json:"results"`
}

// ResolveConflictInput é o corpo de POST /api/v1/sync/conflicts/{id}/resolve.
type ResolveConflictInput struct {
	Resolution string `json:"resolution"`
}
