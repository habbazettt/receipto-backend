package services

import "github.com/habbazettt/receipto-backend/internal/repositories"

type Services struct {
	Auth *AuthService
}

func NewServices(repos *repositories.Repositories) *Services {
	return &Services{
		Auth: NewAuthService(repos.User),
	}
}