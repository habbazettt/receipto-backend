package controllers

import (
	"github.com/gofiber/fiber/v2"

	"github.com/habbazettt/receipto-backend/internal/consts"
	"github.com/habbazettt/receipto-backend/internal/response"
)

type HealthController struct{}

func NewHealthController() *HealthController { return &HealthController{} }

// Handle godoc
// @Summary Service health check
// @Description Returns service status to verify the backend is healthy.
// @Tags Health
// @Produce json
// @Success 200 {object} response.SuccessEnvelope
// @Router /health [get]
func (h *HealthController) Handle(c *fiber.Ctx) error {
	return response.SendSuccess(
		c,
		map[string]interface{}{
			"service": "receipto-backend",
			"status":  "ok",
		},
		"ok",
		consts.StatusOK,
		nil,
	)
}