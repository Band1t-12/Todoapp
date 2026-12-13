package users_postgres_repository

import "github.com/Band1t-12/Todoapp/internal/core/domain"

type UserModel struct {
	ID          int
	Version     int
	FullName    string
	PhoneNumber *string
}

func userDomainsFromModels(userModels []UserModel) []domain.User {
	userDomains := make([]domain.User, 0, len(userModels))

	for _, userModel := range userModels {
		userDomain := domain.NewUser(
			userModel.ID,
			userModel.Version,
			userModel.FullName,
			userModel.PhoneNumber,
		)
		userDomains = append(userDomains, userDomain)
	}

	return userDomains
}
