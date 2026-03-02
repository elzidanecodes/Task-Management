package service

import (
	"context"
	"errors"
	"time"

	"github.com/elzidanecodes/Task-Management/internal/model"
	"github.com/elzidanecodes/Task-Management/internal/repository"
	"github.com/google/uuid"
)

var (
	ErrProjectNameRequired = errors.New("project name is required")
	ErrOwnerIDRequired     = errors.New("owner ID is required")
)

type ProjectService struct {
	repo repository.ProjectRepository
}

func NewProjectService(repo repository.ProjectRepository) *ProjectService {
	return &ProjectService{
		repo: repo,
	}
}

func (s *ProjectService) CreateProject(ctx context.Context, name string, description string, OwnerID uuid.UUID) (*model.Project, error) {
	if name == "" {
		return nil, ErrProjectNameRequired
	}

	if OwnerID == uuid.Nil {
		return nil, ErrOwnerIDRequired
	}

	project := &model.Project{
		ID:          uuid.New(),
		Name:        name,
		Description: description,
		OwnerID:     OwnerID,
		CreatedAt:   time.Now().UTC(),
	}

	err := s.repo.Create(ctx, project)
	if err != nil {
		return nil, err
	}

	return project, nil

}

func (s *ProjectService) ListMyProjects(ctx context.Context, ownerID uuid.UUID) ([]*model.Project, error) {
	if ownerID == uuid.Nil {
		return nil, ErrOwnerIDRequired
	}

	projects, err := s.repo.GetByOwnerID(ctx, ownerID)
	if err != nil {
		return nil, err
	}

	return projects, nil
}
