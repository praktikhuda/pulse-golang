package helper

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// GenerateToken membuat JWT Token yang berlaku selama 24 jam
func GenerateToken(userID string) (string, error) {
	secret := os.Getenv("APP_SECRET")
	if secret == "" {
		return "", errors.New("APP_SECRET tidak ditemukan di environment")
	}

	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ValidateToken mengecek apakah token valid dan mengembalikan claims
func ValidateToken(tokenString string) (jwt.MapClaims, error) {
	secret := os.Getenv("APP_SECRET")
	if secret == "" {
		return nil, errors.New("APP_SECRET tidak ditemukan di environment")
	}

	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("token tidak valid")
}
