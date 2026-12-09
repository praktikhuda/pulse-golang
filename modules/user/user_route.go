package user

import (
	"auth/internal/middleware"

	"github.com/gofiber/fiber/v3"
)

func UserRoutes(router fiber.Router) {
	users := router.Group("/users", middleware.Auth)
	users.Post("/", CreateUserHandler)
	users.Get("/", GetUsersHandler)
	users.Get("/:id", GetUserByIDHandler)
	users.Put("/:id", UpdateUserHandler)
	users.Delete("/:id", DeleteUserHandler)
}