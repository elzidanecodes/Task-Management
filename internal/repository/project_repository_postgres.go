package repository

import (
	"context"
	"database/sql"

	"github.com/elzidanecodes/Task-Management/internal/model"
	"github.com/google/uuid"
)

type projectRepositoryPostgres struct {
	db *sql.DB
}

func NewProjectRepositoryPostgres(db *sql.DB) ProjectRepository {
	return &projectRepositoryPostgres{
		db: db,
	}
}

func (r *projectRepositoryPostgres) Create(ctx context.Context, project *model.Project) error {
	query := `
		INSERT INTO projects (id, name, description, owner_id, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		project.ID,
		project.Name,
		project.Description,
		project.OwnerID,
		project.CreatedAt,
	)

	return err
}

func (r *projectRepositoryPostgres) GetByOwnerID(ctx context.Context, ownerID uuid.UUID) ([]*model.Project, error) {
	query := `
		SELECT id, name, description, owner_id, created_at
		FROM projects
		WHERE owner_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []*model.Project

	for rows.Next() {
		var p model.Project
		if err := rows.Scan(
			&p.ID,
			&p.Name,
			&p.Description,
			&p.OwnerID,
			&p.CreatedAt,
		); err != nil {
			return nil, err
		}

		projects = append(projects, &p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return projects, nil
}
