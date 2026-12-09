package router

import (
	"os"

	"auth/modules/auth"
	"auth/modules/relay"
	"auth/modules/user"

	"github.com/gofiber/fiber/v3"
)

func RegisterRoutes(app *fiber.App) {
	basePath := app.Group(os.Getenv("BASE_PATH"))

	auth.AuthRoutes(basePath)
	user.UserRoutes(basePath)
	relay.RelayRoutes(app)
}