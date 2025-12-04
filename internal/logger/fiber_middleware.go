package logger

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"go.uber.org/zap"
)

func RegisterMiddlewares(app *fiber.App, log *zap.Logger) {
	app.Use(requestid.New())

	app.Use(func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		latency := time.Since(start)

		reqID := c.Get("X-Request-Id")
		if reqID == "" {
			if v := c.Locals("requestid"); v != nil {
				if s, ok := v.(string); ok {
					reqID = s
				}
			}
		}

		var userID interface{}
		if v := c.Locals("user_id"); v != nil {
			userID = v
		}

		status := c.Response().StatusCode()
		fields := []zap.Field{
			zap.String("request_id", reqID),
			zap.String("method", c.Method()),
			zap.String("path", c.OriginalURL()),
			zap.Int("status", status),
			zap.Duration("latency_ms", latency),
			zap.String("client_ip", c.IP()),
			zap.String("user_agent", c.Get("User-Agent")),
		}
		if userID != nil {
			fields = append(fields, zap.Any("user_id", userID))
		}

		switch {
		case status >= 500:
			log.Error("http_request", fields...)
		case status >= 400:
			log.Warn("http_request", fields...)
		default:
			log.Info("http_request", fields...)
		}

		return err
	})
}
