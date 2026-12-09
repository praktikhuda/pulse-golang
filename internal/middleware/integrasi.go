package middleware

import (
	"auth/internal/database"
	"auth/pkg/response"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5"
)

func IntegrasiAuth(c fiber.Ctx) error {
	apiKey := c.Get("X-API-KEY")
	if apiKey == "" {
		return response.Unauthorized(c, "Missing X-API-KEY header")
	}

	ipAddress := c.IP()

	var instansi string
	query := `SELECT instansi FROM service.integrasi WHERE api_key = $1 AND ip = $2`
	err := database.PgxPool.QueryRow(c.Context(), query, apiKey, ipAddress).Scan(&instansi)
	if err != nil {
		if err == pgx.ErrNoRows {
			return response.Unauthorized(c, "Invalid API Key or IP Address")
		}
		return response.InternalError(c, "Failed to validate API Key", err.Error())
	}

	c.Locals("integrasi_instansi", instansi)
	c.Locals("integrasi_ip", ipAddress)

	return c.Next()
}
