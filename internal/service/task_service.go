package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/elzidanecodes/Task-Management/internal/event"
	"github.com/elzidanecodes/Task-Management/internal/model"
	"github.com/elzidanecodes/Task-Management/internal/repository"
	"github.com/google/uuid"
)

var (
	ErrTaskTitleRequired = errors.New("task title is required")
	ErrTaskNotFound      = errors.New("task not found")
	ErrInvalidTaskStatus = errors.New("invalid task status, must be TODO, IN_PROGRESS, or DONE")
)

type TaskService struct {
	repo     repository.TaskRepository
	eventBus event.Bus
}

func NewTaskService(repo repository.TaskRepository, eventBus event.Bus) *TaskService {
	return &TaskService{
		repo:     repo,
		eventBus: eventBus,
	}
}

func (s *TaskService) CreateTask(
	ctx context.Context,
	projectID uuid.UUID,
	title string,
	description string,
) (*model.Task, error) {

	if title == "" {
		return nil, ErrTaskTitleRequired
	}

	task := &model.Task{
		ID:          uuid.New(),
		ProjectID:   projectID,
		Title:       title,
		Description: description,
		Status:      model.StatusTodo,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := s.repo.Create(ctx, task)
	if err != nil {
		return nil, err
	}

	// Publish TaskCreated event
	s.publishEvent(ctx, event.TaskCreated, event.TaskCreatedPayload{
		TaskID:      task.ID,
		ProjectID:   task.ProjectID,
		Title:       task.Title,
		Description: task.Description,
	})

	return task, nil
}

func (s *TaskService) ListTasksByProject(
	ctx context.Context,
	projectID uuid.UUID,
) ([]*model.Task, error) {

	return s.repo.GetByProjectID(ctx, projectID)
}

func (s *TaskService) GetTask(ctx context.Context, taskID uuid.UUID) (*model.Task, error) {
	task, err := s.repo.GetByID(ctx, taskID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}

	return task, nil
}

func (s *TaskService) UpdateTask(
	ctx context.Context,
	taskID uuid.UUID,
	title string,
	description string,
	status string,
) (*model.Task, error) {

	if title == "" {
		return nil, ErrTaskTitleRequired
	}

	if !isValidTaskStatus(status) {
		return nil, ErrInvalidTaskStatus
	}

	task, err := s.repo.GetByID(ctx, taskID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}

	oldStatus := string(task.Status)

	task.Title = title
	task.Description = description
	task.Status = model.TaskStatus(status)
	task.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, task); err != nil {
		return nil, err
	}

	// Publish TaskUpdated event
	s.publishEvent(ctx, event.TaskUpdated, event.TaskUpdatedPayload{
		TaskID:    task.ID,
		Title:     task.Title,
		OldStatus: oldStatus,
		NewStatus: status,
	})

	return task, nil
}

func (s *TaskService) DeleteTask(ctx context.Context, taskID uuid.UUID) error {
	task, err := s.repo.GetByID(ctx, taskID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrTaskNotFound
		}
		return err
	}

	if err := s.repo.Delete(ctx, taskID); err != nil {
		return err
	}

	// Publish TaskDeleted event
	s.publishEvent(ctx, event.TaskDeleted, event.TaskDeletedPayload{
		TaskID:    task.ID,
		ProjectID: task.ProjectID,
	})

	return nil
}

// publishEvent adalah helper internal untuk fire-and-forget event publishing.
// Error di-log tapi tidak menggagalkan operasi utama (eventual consistency).
func (s *TaskService) publishEvent(ctx context.Context, eventType event.EventType, payload any) {
	if s.eventBus == nil {
		return
	}

	e := event.NewEvent(eventType, payload)
	if err := s.eventBus.Publish(ctx, e); err != nil {
		// Log error tapi jangan gagalkan operasi utama
		// Event publishing failure != business logic failure
		_ = err
	}
}

func isValidTaskStatus(status string) bool {
	switch model.TaskStatus(status) {
	case model.StatusTodo, model.StatusInProgress, model.StatusDone:
		return true
	}
	return false
}