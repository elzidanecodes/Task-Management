package repository

import (
	"context"

	"github.com/elzidanecodes/Task-Management/internal/model"
	"github.com/google/uuid"
)

type TaskRepository interface {
	Create(ctx context.Context, task *model.Task) error
	GetByProjectID(ctx context.Context, projectID uuid.UUID) ([]*model.Task, error)
}