package routes

import (
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"github.com/habbazettt/receipto-backend/internal/config"
	"github.com/habbazettt/receipto-backend/internal/controllers"
	"github.com/habbazettt/receipto-backend/internal/middleware"
)

func registerAuthRoutes(group fiber.Router, ctrls *controllers.Controllers, cfg *config.Config, logger *zap.Logger) {
	auth := group.Group("/auth")

	// public auth endpoints
	auth.Post("/register", ctrls.Auth.Register)
	auth.Post("/login", ctrls.Auth.Login)

	// OAuth2 public endpoints
	auth.Get("/oauth/google/login", ctrls.Auth.GoogleLogin)
	auth.Get("/oauth/google/callback", ctrls.Auth.GoogleCallback)

	// protected endpoints (require valid JWT)
	secured := auth.Group("/")
	secured.Use(middleware.JWTProtected(cfg.JWTSecret, logger))

	// protected auth endpoints
	secured.Get("/me", ctrls.Auth.GetMe)
	secured.Get("/oauth/accounts", ctrls.Auth.GetOAuthAccounts)
	secured.Delete("/oauth/accounts/:id", ctrls.Auth.DeleteOAuthAccount)
}
