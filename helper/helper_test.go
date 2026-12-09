package helper

import (
	"os"
	"testing"
)

func TestPasswordHashing(t *testing.T) {
	password := "SecretP@ss123"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}

	if !CheckPasswordHash(password, hash) {
		t.Errorf("CheckPasswordHash failed to verify correct password")
	}

	if CheckPasswordHash("WrongPassword", hash) {
		t.Errorf("CheckPasswordHash verified wrong password")
	}
}

func TestJWTTokenGenerationAndValidation(t *testing.T) {
	_ = os.Setenv("APP_SECRET", "super-secret-key-for-testing-12345")

	userID := "user-uuid-1234"
	token, err := GenerateToken(userID)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	claims, err := ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken failed: %v", err)
	}

	if claims["user_id"] != userID {
		t.Errorf("expected user_id %s, got %v", userID, claims["user_id"])
	}
}