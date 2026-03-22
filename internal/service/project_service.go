package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/elzidanecodes/Task-Management/internal/model"
	"github.com/elzidanecodes/Task-Management/internal/repository"
	"github.com/google/uuid"
)

var (
	ErrProjectNameRequired = errors.New("project name is required")
	ErrOwnerIDRequired     = errors.New("owner ID is required")
	ErrProjectNotFound     = errors.New("project not found")
	ErrUnauthorized        = errors.New("you are not authorized to perform this action")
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

func (s *ProjectService) GetProject(ctx context.Context, projectID uuid.UUID) (*model.Project, error) {
	project, err := s.repo.GetByID(ctx, projectID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, err
	}

	return project, nil
}

func (s *ProjectService) UpdateProject(ctx context.Context, projectID uuid.UUID, name string, description string, ownerID uuid.UUID) (*model.Project, error) {
	if name == "" {
		return nil, ErrProjectNameRequired
	}

	project, err := s.repo.GetByID(ctx, projectID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, err
	}

	if project.OwnerID != ownerID {
		return nil, ErrUnauthorized
	}

	project.Name = name
	project.Description = description

	if err := s.repo.Update(ctx, project); err != nil {
		return nil, err
	}

	return project, nil
}

func (s *ProjectService) DeleteProject(ctx context.Context, projectID uuid.UUID, ownerID uuid.UUID) error {
	project, err := s.repo.GetByID(ctx, projectID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrProjectNotFound
		}
		return err
	}

	if project.OwnerID != ownerID {
		return ErrUnauthorized
	}

	return s.repo.Delete(ctx, projectID)
}
