package auth

import (
	"github.com/gofiber/fiber/v3"
)

func AuthRoutes(router fiber.Router) {
	basePath := router.Group("/auth")
	basePath.Post("/register", RegisterAuth)
	basePath.Post("/login", LoginAuth)
	basePath.Get("/verify", VerifyAuth)
	basePath.Post("/logout", LogoutAuth)
	basePath.Get("/logout", LogoutAuth)
}