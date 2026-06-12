package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get existing Request ID or generate a new UUID
		rid := c.Get("X-Request-ID")
		if rid == "" {
			rid = uuid.New().String()
		}
		
		// Set it in response header and context locals
		c.Set("X-Request-ID", rid)
		c.Locals("requestId", rid)
		
		return c.Next()
	}
}
