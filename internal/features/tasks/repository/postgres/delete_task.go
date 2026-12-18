package tasks_postgres_repository

import (
	"context"
	"fmt"

	core_errors "github.com/Band1t-12/Todoapp/internal/core/errors"
)

func (r *TasksRepository) DeleteTask(ctx context.Context, taskID int) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	sqlQuery := `
	DELETE FROM todoapp.tasks
	WHERE id = $1;
	`

	commandTag, err := r.pool.Exec(ctx, sqlQuery, taskID)
	if err != nil {
		return fmt.Errorf("Exec query: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return fmt.Errorf("Task with id = %d: %w", taskID, core_errors.ErrNotFound)
	}

	return nil
}
