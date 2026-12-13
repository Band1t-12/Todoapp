package user_service

import (
	"context"
	"fmt"

	"github.com/Band1t-12/Todoapp/internal/core/domain"
)

func (s *UsersService) PatchUser(ctx context.Context, userID int, patch domain.UserPatch) (domain.User, error) {
	user, err := s.usersRepository.GetUser(ctx, userID)
	if err != nil {
		return domain.User{}, fmt.Errorf("Get user: %w", err)
	}

	if err := user.ApplyPatch(patch); err != nil {
		return domain.User{}, fmt.Errorf("Apply user patch: %w", err)
	}

	patchedUser, err := s.usersRepository.PatchUser(ctx, userID, user)
	if err != nil {
		return domain.User{}, fmt.Errorf("Patch user: %w", err)
	}

	return patchedUser, nil
}
