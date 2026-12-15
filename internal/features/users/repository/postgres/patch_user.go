package users_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Band1t-12/Todoapp/internal/core/domain"
	core_errors "github.com/Band1t-12/Todoapp/internal/core/errors"
	core_postgres_pool "github.com/Band1t-12/Todoapp/internal/core/repository/postgres/pool"
)

func (r *UsersRepository) PatchUser(ctx context.Context, userID int, user domain.User) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	sqlQuery := `
	UPDATE todoapp.users
	SET 
		full_name = $1,
		phone_number = $2,
		version = version + 1
	WHERE id = $3 AND version = $4
	RETURNING 
		id,
		version,
		full_name,
		phone_number;
	`

	row := r.pool.QueryRow(ctx, sqlQuery, user.FullName, user.PhoneNumber, userID, user.Version)

	var userModel UserModel
	if err := row.Scan(
		&userModel.ID,
		&userModel.Version,
		&userModel.FullName,
		&userModel.PhoneNumber,
	); err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return domain.User{}, fmt.Errorf(
				"User with id = '%d' concurrently accessed: %w",
				userID,
				core_errors.Errconflict,
			)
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
