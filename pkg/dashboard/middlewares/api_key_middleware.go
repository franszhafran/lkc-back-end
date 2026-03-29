package middlewares

import (
	"github.com/franszhafran/lkc-back-end/lib/commons"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/config"
	"github.com/gofiber/fiber/v2"
)

func APIKeyMiddleware() func(c *fiber.Ctx) error {
	return func(c *fiber.Ctx) error {
		apiKey := string(c.Request().Header.Peek("X-API-Key"))
		if apiKey == "" {
			return ErrorHandler(c, commons.UnauthorizedMissingServiceAuthorizationKeyError)
		}
		if apiKey != config.AppConfig.ServiceAuthorizationKey {
			return ErrorHandler(c, commons.UnauthorizedInvalidServiceAuthorizationKeyError)
		}

		return c.Next()
	}
}
