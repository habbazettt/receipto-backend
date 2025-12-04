package middleware

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"go.uber.org/zap"

	"github.com/habbazettt/receipto-backend/internal/config"
)

func RegisterRateLimiter(app *fiber.App, cfg *config.Config, logger *zap.Logger) {
	if cfg == nil || !cfg.RateLimitEnabled {
		logger.Info("rate_limiter_disabled")
		return
	}

	limit := cfg.RateLimitRequests
	window := time.Duration(cfg.RateLimitWindowSecs) * time.Second
	if limit <= 0 {
		limit = 100
	}
	if window <= 0 {
		window = 60 * time.Second
	}

	logger.Info("rate_limiter_enabled", zap.Int("requests", limit), zap.Duration("window", window))

	lmw := limiter.New(limiter.Config{
		Max:        limit,
		Expiration: window,
		LimitReached: func(c *fiber.Ctx) error {
			c.Set("Retry-After", fmt.Sprintf("%d", int(window.Seconds())))
			logger.Warn("rate_limit_exceeded",
				zap.String("ip", c.IP()),
				zap.String("path", c.OriginalURL()),
				zap.String("method", c.Method()),
			)
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"code":    2002,
				"status":  "RATE_LIMIT_EXCEEDED",
				"message": "Rate limit exceeded. Try again later.",
				"data":    nil,
			})
		},
	})

	app.Use(lmw)
}

func NewPerRouteLimiter(max int, window time.Duration, logger *zap.Logger) fiber.Handler {
	if max <= 0 {
		max = 10
	}
	if window <= 0 {
		window = 60 * time.Second
	}
	return limiter.New(limiter.Config{
		Max:        max,
		Expiration: window,
		LimitReached: func(c *fiber.Ctx) error {
			c.Set("Retry-After", fmt.Sprintf("%d", int(window.Seconds())))
			logger.Warn("rate_limit_exceeded_per_route",
				zap.String("ip", c.IP()),
				zap.String("path", c.OriginalURL()),
				zap.String("method", c.Method()),
			)
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"code":    2002,
				"status":  "RATE_LIMIT_EXCEEDED",
				"message": "Rate limit exceeded. Try again later.",
				"data":    nil,
			})
		},
	})
}
