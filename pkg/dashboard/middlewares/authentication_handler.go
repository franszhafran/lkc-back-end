package middlewares

import (
	"github.com/gofiber/fiber/v2"
	"github.com/franszhafran/lkc-back-end/lib/commons"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/config"
)

func AuthenticationHandler() func(c *fiber.Ctx) error {
	return func(c *fiber.Ctx) error {
		serviceAuthorizationKey := string(c.Request().Header.Peek("service-authorization"))
		if serviceAuthorizationKey == "" {
			return ErrorHandler(c, commons.UnauthorizedMissingServiceAuthorizationKeyError)
		}
		if serviceAuthorizationKey != config.AppConfig.ServiceAuthorizationKey {
			return ErrorHandler(c, commons.UnauthorizedInvalidServiceAuthorizationKeyError)
		}

		return c.Next()
	}
}
