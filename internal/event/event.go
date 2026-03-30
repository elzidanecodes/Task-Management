package event

import (
	"time"

	"github.com/google/uuid"
)

// EventType mendefinisikan tipe event yang bisa terjadi dalam system.
type EventType string

const (
	TaskCreated  EventType = "task.created"
	TaskUpdated  EventType = "task.updated"
	TaskAssigned EventType = "task.assigned"
	TaskDeleted  EventType = "task.deleted"
)

// Event adalah unit dasar yang mengalir dalam event system.
// Setiap aksi penting di domain akan menghasilkan Event.
type Event struct {
	ID         uuid.UUID         `json:"id"`
	Type       EventType         `json:"type"`
	Payload    any               `json:"payload"`
	Metadata   map[string]string `json:"metadata,omitempty"`
	OccurredAt time.Time         `json:"occurred_at"`
}

// NewEvent membuat Event baru dengan ID dan timestamp otomatis.
func NewEvent(eventType EventType, payload any) Event {
	return Event{
		ID:         uuid.New(),
		Type:       eventType,
		Payload:    payload,
		Metadata:   make(map[string]string),
		OccurredAt: time.Now(),
	}
}

// WithMetadata menambahkan key-value metadata ke Event (chainable).
func (e Event) WithMetadata(key, value string) Event {
	e.Metadata[key] = value
	return e
}

// --- Event Payloads ---

// TaskCreatedPayload berisi data saat task baru dibuat.
type TaskCreatedPayload struct {
	TaskID      uuid.UUID  `json:"task_id"`
	ProjectID   uuid.UUID  `json:"project_id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	CreatedBy   uuid.UUID  `json:"created_by"`
}

// TaskUpdatedPayload berisi data saat task diupdate.
type TaskUpdatedPayload struct {
	TaskID    uuid.UUID `json:"task_id"`
	Title     string    `json:"title"`
	OldStatus string    `json:"old_status"`
	NewStatus string    `json:"new_status"`
	UpdatedBy uuid.UUID `json:"updated_by"`
}

// TaskAssignedPayload berisi data saat task di-assign ke user.
type TaskAssignedPayload struct {
	TaskID     uuid.UUID `json:"task_id"`
	AssigneeID uuid.UUID `json:"assignee_id"`
	AssignedBy uuid.UUID `json:"assigned_by"`
}

// TaskDeletedPayload berisi data saat task dihapus.
type TaskDeletedPayload struct {
	TaskID    uuid.UUID `json:"task_id"`
	ProjectID uuid.UUID `json:"project_id"`
	DeletedBy uuid.UUID `json:"deleted_by"`
}
