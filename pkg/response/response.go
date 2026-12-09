package response

import (
	"github.com/gofiber/fiber/v3"
)

// Success mengembalikan HTTP 200 OK dengan format standar
func Success(c fiber.Ctx, data any, message ...string) error {
	msg := "Operasi berhasil"
	if len(message) > 0 && message[0] != "" {
		msg = message[0]
	}
	return c.Status(fiber.StatusOK).JSON(Response{
		Status:  "success",
		Message: msg,
		Data:    data,
	})
}

// Created mengembalikan HTTP 201 Created dengan format standar
func Created(c fiber.Ctx, data any, message ...string) error {
	msg := "Data berhasil dibuat"
	if len(message) > 0 && message[0] != "" {
		msg = message[0]
	}
	return c.Status(fiber.StatusCreated).JSON(Response{
		Status:  "success",
		Message: msg,
		Data:    data,
	})
}

// Paginated mengembalikan HTTP 200 OK dengan format paginasi dan metadata standar
func Paginated(c fiber.Ctx, data any, total int64, page, limit int, message ...string) error {
	msg := "Data berhasil diambil"
	if len(message) > 0 && message[0] != "" {
		msg = message[0]
	}
	return c.Status(fiber.StatusOK).JSON(PaginatedResponse{
		Status:  "success",
		Message: msg,
		Data:    data,
		Metadata: Metadata{
			Total: total,
			Page:  page,
			Limit: limit,
		},
	})
}

// CustomError mengembalikan response error kustom dengan status code tertentu
func CustomError(c fiber.Ctx, statusCode int, message string, errDetail ...string) error {
	errStr := ""
	if len(errDetail) > 0 {
		errStr = errDetail[0]
	}
	return c.Status(statusCode).JSON(ErrorResponse{
		Status:  "error",
		Message: message,
		Error:   errStr,
	})
}

// BadRequest mengembalikan HTTP 400 Bad Request
func BadRequest(c fiber.Ctx, message string, errDetail ...string) error {
	return CustomError(c, fiber.StatusBadRequest, message, errDetail...)
}

// Unauthorized mengembalikan HTTP 401 Unauthorized
func Unauthorized(c fiber.Ctx, message ...string) error {
	msg := "Sesi tidak valid atau tidak terautentikasi"
	if len(message) > 0 && message[0] != "" {
		msg = message[0]
	}
	errDetail := ""
	if len(message) > 1 {
		errDetail = message[1]
	}
	return CustomError(c, fiber.StatusUnauthorized, msg, errDetail)
}

// Forbidden mengembalikan HTTP 403 Forbidden
func Forbidden(c fiber.Ctx, message ...string) error {
	msg := "Akses ditolak"
	if len(message) > 0 && message[0] != "" {
		msg = message[0]
	}
	errDetail := ""
	if len(message) > 1 {
		errDetail = message[1]
	}
	return CustomError(c, fiber.StatusForbidden, msg, errDetail)
}

// NotFound mengembalikan HTTP 404 Not Found
func NotFound(c fiber.Ctx, message ...string) error {
	msg := "Data tidak ditemukan"
	if len(message) > 0 && message[0] != "" {
		msg = message[0]
	}
	errDetail := ""
	if len(message) > 1 {
		errDetail = message[1]
	}
	return CustomError(c, fiber.StatusNotFound, msg, errDetail)
}

// InternalError mengembalikan HTTP 500 Internal Server Error
func InternalError(c fiber.Ctx, message string, errDetail ...string) error {
	return CustomError(c, fiber.StatusInternalServerError, message, errDetail...)
}
