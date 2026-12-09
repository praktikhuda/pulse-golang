package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"auth/internal/database"

	"github.com/jackc/pgx/v5"
)

// CreateUser menyimpan user baru ke database
func CreateUser(ctx context.Context, name, email, hashedPassword string) (string, error) {
	var newID string
	var exists int
	
	// 1. Cek apakah email aktif sudah ada
	queryCheck := `SELECT 1 FROM users WHERE email = $1 AND deleted_at IS NULL`
	err := database.PgxPool.QueryRow(ctx, queryCheck, email).Scan(&exists)
	
	if err == nil {
		return "", errors.New("email sudah dipakai")
	} else if err != pgx.ErrNoRows {
		return "", err
	}

	// 2. Insert data
	queryInsert := `INSERT INTO users (name, email, password) VALUES ($1, $2, $3) RETURNING id`
	
	err = database.PgxPool.QueryRow(ctx, queryInsert, name, email, hashedPassword).Scan(&newID)
	if err != nil {
		return "", err
	}
	
	return newID, nil
}

func GetUserByEmail(ctx context.Context, email string) (*User, error) {
	var user User
	
	query := `SELECT id, email, password, name, avatar_url, google_id, created_at, updated_at, deleted_at 
	          FROM users 
	          WHERE email = $1 AND deleted_at IS NULL`

	err := database.PgxPool.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.Password,
		&user.Name,
		&user.AvatarURL,
		&user.GoogleID,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.DeletedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.New("user tidak ditemukan")
		}
		return nil, err
	}
	return &user, nil
}

func IsDomainAllowed(ctx context.Context, domain string) bool {
	var id string

	query := `SELECT id FROM allowed_apps WHERE domain = $1 AND deleted_at IS NULL`

	err := database.PgxPool.QueryRow(ctx, query, domain).Scan(&id)

	if err != nil {
		return false
	}

	return id != ""
}

// hashToken menghasilkan SHA-256 string hex dari token JWT
func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

// RevokeToken memasukkan token JWT ke dalam daftar blacklist revoked_tokens
func RevokeToken(ctx context.Context, tokenString string, expiresAt time.Time, userID string) error {
	tokenHash := hashToken(tokenString)

	var uid any
	if userID != "" {
		uid = userID
	} else {
		uid = nil
	}

	query := `
		INSERT INTO revoked_tokens (token_hash, user_id, expires_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (token_hash) DO NOTHING
	`
	_, err := database.PgxPool.Exec(ctx, query, tokenHash, uid, expiresAt)
	return err
}

// IsTokenRevoked memeriksa apakah token JWT telah dicabut/di-blacklist
func IsTokenRevoked(ctx context.Context, tokenString string) bool {
	tokenHash := hashToken(tokenString)

	var exists int
	query := `SELECT 1 FROM revoked_tokens WHERE token_hash = $1 LIMIT 1`
	err := database.PgxPool.QueryRow(ctx, query, tokenHash).Scan(&exists)
	if err != nil {
		return false
	}

	return exists == 1
}