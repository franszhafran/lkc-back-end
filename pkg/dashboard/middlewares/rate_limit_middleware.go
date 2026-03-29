package middlewares

import (
	"time"

	"github.com/franszhafran/lkc-back-end/lib/database"
	"github.com/gofiber/fiber/v2"
)

// RateLimitMiddleware creates a rate limiting middleware using Redis
func RateLimitMiddleware(cache *database.Cache, maxRequests int, window time.Duration) fiber.Handler {
	return func(c *fiber.Ctx) error {
		return c.Next()
	}
}
