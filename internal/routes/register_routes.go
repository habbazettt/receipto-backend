package routes

import (
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"github.com/habbazettt/receipto-backend/internal/controllers"
)

func RegisterRoutes(app *fiber.App, logger *zap.Logger, ctrls *controllers.Controllers) {
	api := app.Group("/api")
	v1 := api.Group("/v1")

	// centralized health route
	v1.Get("/health", ctrls.Health.Handle)
	registerAuthRoutes(v1, ctrls)

	logger.Info("routes_registered")
}
