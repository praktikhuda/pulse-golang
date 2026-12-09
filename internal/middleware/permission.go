package middleware

import (
	"auth/pkg/response"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
)

func RequirePermission(permission string) fiber.Handler {
	return func(c fiber.Ctx) error {
		claims, ok := c.Locals("user").(jwt.MapClaims)
		if !ok {
			return response.Unauthorized(c, "Unauthorized")
		}

		view, ok := claims["view"].([]interface{})
		if !ok {
			return response.Forbidden(c, "Forbidden: No permissions")
		}

		for _, p := range view {
			if p.(string) == permission {
				return c.Next()
			}
		}

		return response.Forbidden(c, "Forbidden: Missing permission "+permission)
	}
}
