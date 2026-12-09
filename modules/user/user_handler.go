package user

import (
	"strconv"
	"strings"

	"auth/helper"
	"auth/pkg/response"

	"github.com/gofiber/fiber/v3"
)

// CreateUserHandler membuat user baru
func CreateUserHandler(c fiber.Ctx) error {
	var req CreateUserRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.BadRequest(c, "Format request tidak valid", err.Error())
	}

	if req.Name == "" || req.Email == "" || req.Password == "" {
		return response.BadRequest(c, "validasi gagal", "Name, email, dan password wajib diisi")
	}

	hashedPassword, err := helper.HashPassword(req.Password)
	if err != nil {
		return response.InternalError(c, "gagal memproses password", err.Error())
	}

	ctx := c.Context()
	userID, err := CreateUser(ctx, req.Name, strings.ToLower(req.Email), hashedPassword)
	if err != nil {
		return response.BadRequest(c, "gagal membuat user", err.Error())
	}

	return response.Created(c, fiber.Map{"id": userID}, "user berhasil dibuat")
}

// GetUsersHandler mengambil daftar user dengan pagination dan search
func GetUsersHandler(c fiber.Ctx) error {
	search := c.Query("search")
	page, _ := strconv.Atoi(c.Query("page", "1"))
	if page < 1 {
		page = 1
	}

	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit
	ctx := c.Context()

	users, total, err := GetUsers(ctx, search, limit, offset)
	if err != nil {
		return response.InternalError(c, "gagal mengambil data user", err.Error())
	}

	return response.Paginated(c, users, int64(total), page, limit, "daftar user berhasil diambil")
}

// GetUserByIDHandler mengambil detail user berdasarkan ID
func GetUserByIDHandler(c fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return response.BadRequest(c, "parameter id wajib diisi")
	}

	ctx := c.Context()
	u, err := GetUserByID(ctx, id)
	if err != nil {
		return response.NotFound(c, "user tidak ditemukan", err.Error())
	}

	return response.Success(c, u, "detail user berhasil diambil")
}

// UpdateUserHandler memperbarui data user
func UpdateUserHandler(c fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return response.BadRequest(c, "parameter id wajib diisi")
	}

	var req UpdateUserRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.BadRequest(c, "Format request tidak valid", err.Error())
	}

	var hashedPassword *string
	if req.Password != nil && *req.Password != "" {
		h, err := helper.HashPassword(*req.Password)
		if err != nil {
			return response.InternalError(c, "gagal memproses password baru", err.Error())
		}
		hashedPassword = &h
	}

	ctx := c.Context()
	err := UpdateUser(ctx, id, req.Name, req.AvatarURL, hashedPassword)
	if err != nil {
		if err.Error() == "user tidak ditemukan" {
			return response.NotFound(c, "user tidak ditemukan", err.Error())
		}
		return response.InternalError(c, "gagal memperbarui user", err.Error())
	}

	return response.Success(c, fiber.Map{"id": id}, "user berhasil diperbarui")
}

// DeleteUserHandler melakukan soft delete pada user
func DeleteUserHandler(c fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return response.BadRequest(c, "parameter id wajib diisi")
	}

	ctx := c.Context()
	err := SoftDeleteUser(ctx, id)
	if err != nil {
		return response.NotFound(c, "user tidak ditemukan", err.Error())
	}

	return response.Success(c, fiber.Map{"id": id}, "user berhasil dihapus")
}
