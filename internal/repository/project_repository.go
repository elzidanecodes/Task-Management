package repository

import (
	"context"
	"github.com/elzidanecodes/Task-Management/internal/model"
	"github.com/google/uuid"
)

type ProjectRepository interface {
	Create(ctx context.Context, project *model.Project) error
	GetByOwnerID(ctx context.Context, ownerID uuid.UUID) ([]*model.Project, error)
}
