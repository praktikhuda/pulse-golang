package auth

import (
	"net/url"
	"strings"
	"time"

	"auth/helper"
	"auth/pkg/response"

	"github.com/gofiber/fiber/v3"
)

// RegisterAuth endpoint handler untuk registrasi
func RegisterAuth(c fiber.Ctx) error {
	var req RegisterRequest

	if err := c.Bind().Body(&req); err != nil {
		return response.BadRequest(c, "payload tidak sesuai", "Format request tidak valid")
	}

	hashedPassword, err := helper.HashPassword(req.Password)
	if err != nil {
		return response.InternalError(c, "gagal mengenkripsi password", err.Error())
	}

	ctx := c.Context()

	userID, err := CreateUser(ctx, req.Name, strings.ToLower(req.Email), hashedPassword)
	if err != nil {
		return response.InternalError(c, "gagal menambah user", err.Error())
	}

	return response.Created(c, fiber.Map{"id": userID}, "registrasi berhasil")
}

// LoginAuth endpoint handler untuk login
func LoginAuth(c fiber.Ctx) error {
	var req LoginRequest

	if err := c.Bind().Body(&req); err != nil {
		return response.BadRequest(c, "payload tidak sesuai", "Format request tidak valid")
	}

	if req.Redirect == "" {
		req.Redirect = c.Query("redirect")
	}

	ctx := c.Context()

	user, err := GetUserByEmail(ctx, strings.ToLower(req.Email))
	if err != nil {
		return response.Forbidden(c, "tidak memiliki akses", err.Error())
	}

	if user.Password == nil {
		return response.Forbidden(c, "Akun ini terdaftar dengan Google. Silakan login menggunakan Google.", "Password tidak disetel")
	}

	if !helper.CheckPasswordHash(req.Password, *user.Password) {
		return response.Forbidden(c, "tidak memiliki akses", "Email atau password salah")
	}

	token, err := helper.GenerateToken(user.ID)
	if err != nil {
		return response.InternalError(c, "gagal membuat sesi login", err.Error())
	}

	var redirectURL string
	if req.Redirect != "" {
		u, err := url.Parse(req.Redirect)
		if err == nil && u.Hostname() != "" {
			if IsDomainAllowed(ctx, u.Hostname()) {
				q := u.Query()
				q.Set("token", token)
				u.RawQuery = q.Encode()
				redirectURL = u.String()
			} else {
				return response.Forbidden(c, "Aplikasi/Domain tidak memiliki izin SSO", "Domain unauthorized")
			}
		} else {
			return response.Forbidden(c, "Format URL redirect tidak valid", "Invalid URL")
		}
	}

	responseData := fiber.Map{
		"token": token,
	}

	if redirectURL != "" {
		responseData["redirect_url"] = redirectURL
	}

	return response.Success(c, responseData, "login berhasil")
}

// VerifyAuth memeriksa apakah token JWT valid dan belum dicabut
func VerifyAuth(c fiber.Ctx) error {
	authHeader := c.Get("Authorization")

	if authHeader == "" || len(authHeader) < 8 || authHeader[:7] != "Bearer " {
		return response.Unauthorized(c, "tidak terautentikasi", "Header Authorization tidak ditemukan atau format salah")
	}

	tokenString := authHeader[7:]
	ctx := c.Context()

	if IsTokenRevoked(ctx, tokenString) {
		return response.Unauthorized(c, "sesi telah berakhir", "Token telah dicabut (telah logout)")
	}

	claims, err := helper.ValidateToken(tokenString)
	if err != nil {
		return response.Unauthorized(c, "sesi tidak valid", "Token tidak valid atau telah kedaluwarsa")
	}

	return response.Success(c, claims, "autentikasi valid")
}

// LogoutAuth menangani pencabutan token dan redirect SSO
func LogoutAuth(c fiber.Ctx) error {
	ctx := c.Context()
	authHeader := c.Get("Authorization")

	if authHeader != "" && len(authHeader) >= 8 && authHeader[:7] == "Bearer " {
		tokenString := authHeader[7:]
		claims, err := helper.ValidateToken(tokenString)
		if err == nil {
			var userID string
			if uid, ok := claims["user_id"].(string); ok {
				userID = uid
			}

			var expiresAt time.Time
			if exp, ok := claims["exp"].(float64); ok {
				expiresAt = time.Unix(int64(exp), 0)
			} else {
				expiresAt = time.Now().Add(24 * time.Hour)
			}

			_ = RevokeToken(ctx, tokenString, expiresAt, userID)
		}
	}

	var req LogoutRequest
	_ = c.Bind().Body(&req)

	if req.Redirect == "" {
		req.Redirect = c.Query("redirect")
	}

	var redirectURL string
	if req.Redirect != "" {
		u, err := url.Parse(req.Redirect)
		if err == nil && u.Hostname() != "" {
			if IsDomainAllowed(ctx, u.Hostname()) {
				redirectURL = req.Redirect
			} else {
				return response.Forbidden(c, "Aplikasi/Domain tidak memiliki izin SSO", "Domain unauthorized")
			}
		} else {
			return response.Forbidden(c, "Format URL redirect tidak valid", "Invalid URL")
		}
	}

	responseData := fiber.Map{}
	if redirectURL != "" {
		responseData["redirect_url"] = redirectURL
	}

	return response.Success(c, responseData, "logout berhasil")
}
