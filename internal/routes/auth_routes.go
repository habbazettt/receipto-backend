package routes

import (
	"github.com/gofiber/fiber/v2"

	"github.com/habbazettt/receipto-backend/internal/controllers"
)

func registerAuthRoutes(group fiber.Router, ctrls *controllers.Controllers) {
	auth := group.Group("/auth")
	auth.Post("/register", ctrls.Auth.Register)
	auth.Post("/login", ctrls.Auth.Login)

	// OAuth2 endpoints
	auth.Get("/oauth/google/login", ctrls.Auth.GoogleLogin)
	auth.Get("/oauth/google/callback", ctrls.Auth.GoogleCallback)
}
