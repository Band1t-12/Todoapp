package user_service

import (
	"context"
	"fmt"

	"github.com/Band1t-12/Todoapp/internal/core/domain"
)

func (s *UsersService) GetUser(ctx context.Context, userID int) (domain.User, error) {
	user, err := s.usersRepository.GetUser(ctx, userID)
	if err != nil {
		return domain.User{}, fmt.Errorf("Delete user: %w", err)
	}

	return user, nil
}
