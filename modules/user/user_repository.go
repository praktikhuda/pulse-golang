package user

import (
	"context"
	"errors"
	"fmt"

	"auth/internal/database"

	"github.com/jackc/pgx/v5"
)

// CreateUser menyimpan user baru ke database
func CreateUser(ctx context.Context, name, email, hashedPassword string) (string, error) {
	var exists int
	queryCheck := `SELECT 1 FROM users WHERE email = $1 AND deleted_at IS NULL`
	err := database.PgxPool.QueryRow(ctx, queryCheck, email).Scan(&exists)
	if err == nil {
		return "", errors.New("email sudah dipakai")
	} else if err != pgx.ErrNoRows {
		return "", err
	}

	var newID string
	queryInsert := `INSERT INTO users (name, email, password) VALUES ($1, $2, $3) RETURNING id`
	err = database.PgxPool.QueryRow(ctx, queryInsert, name, email, hashedPassword).Scan(&newID)
	if err != nil {
		return "", err
	}

	return newID, nil
}

// GetUsers mengambil daftar user aktif dengan pagination dan search
func GetUsers(ctx context.Context, search string, limit, offset int) ([]UserResponse, int, error) {
	var total int
	countQuery := `SELECT COUNT(*) FROM users WHERE deleted_at IS NULL`
	if search != "" {
		countQuery += fmt.Sprintf(" AND (name ILIKE '%%%s%%' OR email ILIKE '%%%s%%')", search, search)
	}

	err := database.PgxPool.QueryRow(ctx, countQuery).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	dataQuery := `SELECT id, email, name, avatar_url, google_id, created_at, updated_at 
	              FROM users 
	              WHERE deleted_at IS NULL`
	if search != "" {
		dataQuery += fmt.Sprintf(" AND (name ILIKE '%%%s%%' OR email ILIKE '%%%s%%')", search, search)
	}
	dataQuery += " ORDER BY created_at DESC LIMIT $1 OFFSET $2"

	rows, err := database.PgxPool.Query(ctx, dataQuery, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	users := []UserResponse{}
	for rows.Next() {
		var u UserResponse
		err := rows.Scan(
			&u.ID,
			&u.Email,
			&u.Name,
			&u.AvatarURL,
			&u.GoogleID,
			&u.CreatedAt,
			&u.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, u)
	}

	return users, total, nil
}

// GetUserByID mengambil data user berdasarkan ID yang masih aktif
func GetUserByID(ctx context.Context, id string) (*UserResponse, error) {
	var u UserResponse
	query := `SELECT id, email, name, avatar_url, google_id, created_at, updated_at 
	          FROM users 
	          WHERE id = $1 AND deleted_at IS NULL`

	err := database.PgxPool.QueryRow(ctx, query, id).Scan(
		&u.ID,
		&u.Email,
		&u.Name,
		&u.AvatarURL,
		&u.GoogleID,
		&u.CreatedAt,
		&u.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.New("user tidak ditemukan")
		}
		return nil, err
	}

	return &u, nil
}

// UpdateUser memperbarui informasi user
func UpdateUser(ctx context.Context, id string, name, avatarURL, hashedPassword *string) error {
	// Pastikan user ada dan belum dihapus
	var exists int
	checkQuery := `SELECT 1 FROM users WHERE id = $1 AND deleted_at IS NULL`
	err := database.PgxPool.QueryRow(ctx, checkQuery, id).Scan(&exists)
	if err != nil {
		if err == pgx.ErrNoRows {
			return errors.New("user tidak ditemukan")
		}
		return err
	}

	updateQuery := `
		UPDATE users 
		SET name = COALESCE($2, name),
		    avatar_url = COALESCE($3, avatar_url),
		    password = COALESCE($4, password),
		    updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`
	_, err = database.PgxPool.Exec(ctx, updateQuery, id, name, avatarURL, hashedPassword)
	return err
}

// SoftDeleteUser menandai user sebagai terhapus
func SoftDeleteUser(ctx context.Context, id string) error {
	query := `UPDATE users SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL`
	cmdTag, err := database.PgxPool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if cmdTag.RowsAffected() == 0 {
		return errors.New("user tidak ditemukan")
	}

	return nil
}