package middleware

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"strings"

	"auth/internal/database"
	"auth/pkg/response"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
)

func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

// Auth adalah middleware untuk memvalidasi Authorization: Bearer <token>
func Auth(c fiber.Ctx) error {
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return response.Unauthorized(c, "tidak terautentikasi", "Header Authorization tidak ditemukan")
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return response.Unauthorized(c, "tidak terautentikasi", "Format header Authorization harus 'Bearer <token>'")
	}

	tokenString := parts[1]
	ctx := c.Context()

	// 1. Cek apakah token sudah pernah dicabut (di-logout)
	tokenHash := hashToken(tokenString)
	var isRevoked int
	errCheck := database.PgxPool.QueryRow(ctx, "SELECT 1 FROM revoked_tokens WHERE token_hash = $1 LIMIT 1", tokenHash).Scan(&isRevoked)
	if errCheck == nil && isRevoked == 1 {
		return response.Unauthorized(c, "sesi telah berakhir", "Token telah dicabut (telah logout)")
	}

	// 2. Validasi tanda tangan dan masa berlaku token JWT
	jwtSecret := os.Getenv("APP_SECRET")
	if jwtSecret == "" {
		return response.InternalError(c, "konfigurasi server tidak lengkap", "APP_SECRET belum disetel")
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(jwtSecret), nil
	})

	if err != nil || !token.Valid {
		return response.Unauthorized(c, "sesi tidak valid", "Token tidak valid atau telah kedaluwarsa")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return response.Unauthorized(c, "sesi tidak valid", "Klaim token tidak valid")
	}

	// 3. Simpan data user ke Locals agar bisa diakses oleh handler downstream
	c.Locals("user", claims)
	if uid, ok := claims["user_id"].(string); ok {
		c.Locals("user_id", uid)
	}

	return c.Next()
}
