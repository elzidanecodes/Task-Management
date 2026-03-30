package handler

import (
	"context"
	"log"

	"github.com/elzidanecodes/Task-Management/internal/event"
)

// OnTaskCreatedNotify mensimulasikan pengiriman notifikasi saat task dibuat.
// Di production, ini bisa kirim email, push notification, Slack message, dll.
func OnTaskCreatedNotify(ctx context.Context, e event.Event) error {
	payload, ok := e.Payload.(event.TaskCreatedPayload)
	if !ok {
		return nil
	}

	log.Printf("[NOTIFY] 📬 New task created: %q in project %s",
		payload.Title, payload.ProjectID)

	// TODO: Implementasi real notification
	// - Email ke project owner
	// - Push notification ke team members
	// - Slack webhook

	return nil
}

// OnTaskAssignedNotify mensimulasikan notifikasi saat task di-assign.
func OnTaskAssignedNotify(ctx context.Context, e event.Event) error {
	payload, ok := e.Payload.(event.TaskAssignedPayload)
	if !ok {
		return nil
	}

	log.Printf("[NOTIFY] 📬 Task %s assigned to user %s",
		payload.TaskID, payload.AssigneeID)

	// TODO: Implementasi real notification
	// - Email ke assignee
	// - Push notification ke assignee

	return nil
}

// OnTaskUpdatedNotify mensimulasikan notifikasi saat status task berubah.
func OnTaskUpdatedNotify(ctx context.Context, e event.Event) error {
	payload, ok := e.Payload.(event.TaskUpdatedPayload)
	if !ok {
		return nil
	}

	// Hanya notify jika status berubah
	if payload.OldStatus == payload.NewStatus {
		return nil
	}

	log.Printf("[NOTIFY] 📬 Task %s status changed: %s → %s",
		payload.TaskID, payload.OldStatus, payload.NewStatus)

	// TODO: Implementasi real notification
	// - Notify assignee kalau status berubah
	// - Notify project owner kalau task DONE

	return nil
}
