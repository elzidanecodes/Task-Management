package service

import (
	"context"
	"errors"
	"time"

	"github.com/elzidanecodes/Task-Management/internal/model"
	"github.com/elzidanecodes/Task-Management/internal/repository"
	"github.com/google/uuid"
)

var ErrTaskTitleRequired = errors.New("task title is required")

type TaskService struct {
	repo repository.TaskRepository
}

func NewTaskService(repo repository.TaskRepository) *TaskService {
	return &TaskService{repo: repo}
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

	return task, nil
}

func (s *TaskService) ListTasksByProject(
	ctx context.Context,
	projectID uuid.UUID,
) ([]*model.Task, error) {

	return s.repo.GetByProjectID(ctx, projectID)
}