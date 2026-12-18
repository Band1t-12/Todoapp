package tasks_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Band1t-12/Todoapp/internal/core/domain"
	core_errors "github.com/Band1t-12/Todoapp/internal/core/errors"
	core_postgres_pool "github.com/Band1t-12/Todoapp/internal/core/repository/postgres/pool"
)

func (r *TasksRepository) GetTask(ctx context.Context, taskID int) (domain.Task, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	sqlQuery := `
	SELECT * FROM todoapp.tasks
	WHERE id = $1;
	`

	row := r.pool.QueryRow(ctx, sqlQuery, taskID)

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
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return domain.Task{}, fmt.Errorf(
				"Task with 'id' = %d: %w",
				taskID,
				core_errors.ErrNotFound,
			)
		}

		return domain.Task{}, fmt.Errorf("Scan error: %w", err)
	}

	taskDomain := taskDomainFromModel(taskModel)

	return taskDomain, nil
}
