package repository

import (
	"context"
	"database/sql"

	"github.com/elzidanecodes/Task-Management/internal/model"
	"github.com/google/uuid"
)

type taskRepositoryPostgres struct {
	db *sql.DB
}

func NewTaskRepositoryPostgres(db *sql.DB) TaskRepository {
	return &taskRepositoryPostgres{
		db: db,
	}
}

func (r *taskRepositoryPostgres) Create(ctx context.Context, task *model.Task) error {

	query := `
	INSERT INTO tasks (id, project_id, title, description, status, assignee_id, created_at, updated_at)
	VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		task.ID,
		task.ProjectID,
		task.Title,
		task.Description,
		task.Status,
		task.AssigneeID,
		task.CreatedAt,
		task.UpdatedAt,
	)

	return err
}

func (r *taskRepositoryPostgres) GetByProjectID(ctx context.Context, projectID uuid.UUID) ([]*model.Task, error) {

	query := `
	SELECT id, project_id, title, description, status, assignee_id, created_at, updated_at
	FROM tasks
	WHERE project_id = $1
	ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*model.Task

	for rows.Next() {

		var t model.Task

		err := rows.Scan(
			&t.ID,
			&t.ProjectID,
			&t.Title,
			&t.Description,
			&t.Status,
			&t.AssigneeID,
			&t.CreatedAt,
			&t.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		tasks = append(tasks, &t)
	}

	return tasks, nil
}