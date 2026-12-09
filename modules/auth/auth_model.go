package auth

import "time"

// RegisterRequest payload untuk registrasi
type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginRequest payload untuk login
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Redirect string `json:"redirect,omitempty"` // URL untuk SSO redirect
}

// LogoutRequest payload untuk logout
type LogoutRequest struct {
	Redirect string `json:"redirect,omitempty"` // URL untuk SSO redirect
}

type User struct {
	ID        string     `json:"id"`
	Email     string     `json:"email"`
	Password  *string    `json:"-"` // Tidak dikembalikan di response JSON, tipe pointer karena bisa NULL
	Name      string     `json:"name"`
	AvatarURL *string    `json:"avatar_url"`
	GoogleID  *string    `json:"google_id"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"-"`
}