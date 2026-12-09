package user

import "time"

// User merepresentasikan entitas database tabel users
type User struct {
	ID        string     `json:"id"`
	Email     string     `json:"email"`
	Password  *string    `json:"-"`
	Name      string     `json:"name"`
	AvatarURL *string    `json:"avatar_url"`
	GoogleID  *string    `json:"google_id"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"-"`
}

// CreateUserRequest payload untuk membuat user baru
type CreateUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// UpdateUserRequest payload untuk memperbarui user
type UpdateUserRequest struct {
	Name      *string `json:"name,omitempty"`
	AvatarURL *string `json:"avatar_url,omitempty"`
	Password  *string `json:"password,omitempty"`
}

// UserResponse DTO data user yang aman dikembalikan ke client
type UserResponse struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	AvatarURL *string   `json:"avatar_url"`
	GoogleID  *string   `json:"google_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}