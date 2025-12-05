package routes

import (
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"github.com/habbazettt/receipto-backend/internal/config"
	"github.com/habbazettt/receipto-backend/internal/controllers"
)

func RegisterRoutes(app *fiber.App, logger *zap.Logger, ctrls *controllers.Controllers, cfg *config.Config) {
	api := app.Group("/api")
	v1 := api.Group("/v1")

	// centralized health route
	v1.Get("/health", ctrls.Health.Handle)

	// auth routes need cfg + logger
	registerAuthRoutes(v1, ctrls, cfg, logger)

	logger.Info("routes_registered")
}
