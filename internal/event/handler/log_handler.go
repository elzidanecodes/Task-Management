package handler

import (
	"context"
	"log"

	"github.com/elzidanecodes/Task-Management/internal/event"
)

// OnTaskCreatedLog meng-log detail task yang baru dibuat.
func OnTaskCreatedLog(ctx context.Context, e event.Event) error {
	payload, ok := e.Payload.(event.TaskCreatedPayload)
	if !ok {
		log.Printf("[LOG-HANDLER] invalid payload for TaskCreated: %T", e.Payload)
		return nil
	}

	log.Printf("[LOG-HANDLER] TaskCreated → id=%s project=%s title=%q",
		payload.TaskID, payload.ProjectID, payload.Title)
	return nil
}

// OnTaskUpdatedLog meng-log perubahan status task.
func OnTaskUpdatedLog(ctx context.Context, e event.Event) error {
	payload, ok := e.Payload.(event.TaskUpdatedPayload)
	if !ok {
		log.Printf("[LOG-HANDLER] invalid payload for TaskUpdated: %T", e.Payload)
		return nil
	}

	log.Printf("[LOG-HANDLER] TaskUpdated → id=%s status=%s→%s title=%q",
		payload.TaskID, payload.OldStatus, payload.NewStatus, payload.Title)
	return nil
}

// OnTaskDeletedLog meng-log task yang dihapus.
func OnTaskDeletedLog(ctx context.Context, e event.Event) error {
	payload, ok := e.Payload.(event.TaskDeletedPayload)
	if !ok {
		log.Printf("[LOG-HANDLER] invalid payload for TaskDeleted: %T", e.Payload)
		return nil
	}

	log.Printf("[LOG-HANDLER] TaskDeleted → id=%s project=%s",
		payload.TaskID, payload.ProjectID)
	return nil
}

// OnTaskAssignedLog meng-log assignment task ke user.
func OnTaskAssignedLog(ctx context.Context, e event.Event) error {
	payload, ok := e.Payload.(event.TaskAssignedPayload)
	if !ok {
		log.Printf("[LOG-HANDLER] invalid payload for TaskAssigned: %T", e.Payload)
		return nil
	}

	log.Printf("[LOG-HANDLER] TaskAssigned → task=%s assignee=%s by=%s",
		payload.TaskID, payload.AssigneeID, payload.AssignedBy)
	return nil
}
