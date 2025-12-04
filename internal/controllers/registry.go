package controllers

import (
	"go.uber.org/zap"

	"github.com/habbazettt/receipto-backend/internal/services"
)

type Controllers struct {
	Health *HealthController
	Auth   *AuthController
}

func NewControllers(svcs *services.Services, logger *zap.Logger) *Controllers {
	var authSvc *services.AuthService
	if svcs != nil {
		authSvc = svcs.Auth
	}
	return &Controllers{
		Health: NewHealthController(),
		Auth:   NewAuthController(authSvc, logger),
	}
}
