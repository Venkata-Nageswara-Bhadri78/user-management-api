package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
	"well-found-api/internal/logger"
)

func Logger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		// Process request
		err := c.Next()

		duration := time.Since(start)

		// Retrieve the requestId injected earlier
		reqID, _ := c.Locals("requestId").(string)

		// Get HTTP response status code
		status := c.Response().StatusCode()

		logger.Log.Info("Request handled",
			zap.String("requestId", reqID),
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.Int("status", status),
			zap.Duration("duration", duration),
			zap.String("ip", c.IP()),
		)

		return err
	}
}
