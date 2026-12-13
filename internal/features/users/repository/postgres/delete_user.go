package users_postgres_repository

import (
	"context"
	"fmt"

	core_errors "github.com/Band1t-12/Todoapp/internal/core/errors"
)

func (r *UsersRepository) DeleteUser(ctx context.Context, userID int) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	sqlQuery := `
	DELETE FROM todoapp.users
	WHERE users.id = $1;
	`

	commandTag, err := r.pool.Exec(ctx, sqlQuery, userID)
	if err != nil {
		return fmt.Errorf("Exec query: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return fmt.Errorf("User with id = %d: %w", userID, core_errors.ErrNotFound)
	}

	return nil
}
