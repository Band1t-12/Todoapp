package users_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Band1t-12/Todoapp/internal/core/domain"
	core_errors "github.com/Band1t-12/Todoapp/internal/core/errors"
	core_postgres_pool "github.com/Band1t-12/Todoapp/internal/core/repository/postgres/pool"
)

func (r *UsersRepository) GetUser(ctx context.Context, userID int) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	sqlQuery := `
	SELECT * FROM todoapp.users
	WHERE users.id = $1;
	`

	row := r.pool.QueryRow(ctx, sqlQuery, userID)

	var userModel UserModel

	err := row.Scan(
		&userModel.ID,
		&userModel.Version,
		&userModel.FullName,
		&userModel.PhoneNumber,
	)
	if err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return domain.User{}, fmt.Errorf("User with id = %d: %w", userID, core_errors.ErrNotFound)
		}
		return domain.User{}, fmt.Errorf("Scan error: %w", err)
	}

	userDomain := domain.NewUser(
		userModel.ID,
		userModel.Version,
		userModel.FullName,
		userModel.PhoneNumber,
	)

	return userDomain, nil
}
