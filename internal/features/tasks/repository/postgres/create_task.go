package tasks_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Band1t-12/Todoapp/internal/core/domain"
	core_postgres_pool "github.com/Band1t-12/Todoapp/internal/core/repository/postgres/pool"
	"github.com/jackc/pgx/v5"
)

func (r *TasksRepository) CreateTask(ctx context.Context, task domain.Task) (domain.Task, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	sqlQuery := `
	INSERT INTO todoapp.tasks (title, description, completed, created_at, completed_at, author_id)
	VALUES($1, $2, $3, $4, $5, $6)
	RETURNING id, version, title, description, completed, created_at, completed_at, author_id;
	`

	row := r.pool.QueryRow(
		ctx,
		sqlQuery,
		task.Title,
		task.Description,
		task.Completed,
		task.CreatedAt,
		task.CompletedAt,
		task.AuthorID,
	)

	var taskModel TaskModel

	err := row.Scan(
		&taskModel.ID,
		&taskModel.Version,
		&taskModel.Title,
		&taskModel.Description,
		&taskModel.Completed,
		&taskModel.CreatedAt,
		&taskModel.CompletedAt,
		&taskModel.AuthorID,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Task{}, fmt.Errorf(
				"%v: User with id = '%d' not found: %w",
				err,
				task.AuthorID,
				core_postgres_pool.ErrViolatesForeignKey,
			)
		}

		return domain.Task{}, fmt.Errorf("Scan error: %w", err)
	}

	taskDomain := domain.NewTask(
		taskModel.ID,
		taskModel.Version,
		taskModel.Title,
		taskModel.Description,
		taskModel.Completed,
		taskModel.CreatedAt,
		taskModel.CompletedAt,
		taskModel.AuthorID,
	)

	return taskDomain, nil
}
