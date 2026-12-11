package auth

import (
	"testing"
	"time"
)

func TestPasswordHashAndCheck(t *testing.T) {
	hash, err := HashPassword("my-secret-pass")
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	if hash == "my-secret-pass" {
		t.Fatal("password hash must not equal plaintext")
	}
	if !CheckPassword(hash, "my-secret-pass") {
		t.Error("expected CheckPassword to return true for matching password")
	}
	if CheckPassword(hash, "wrong-pass") {
		t.Error("expected CheckPassword to return false for wrong password")
	}
}

func TestSignAndVerifyToken(t *testing.T) {
	secret := "test-jwt-secret"
	token, _, err := SignToken(secret, "user_1", "operator@agentvault.local", "operator", time.Hour)
	if err != nil {
		t.Fatalf("SignToken failed: %v", err)
	}

	claims, err := VerifyToken(secret, token)
	if err != nil {
		t.Fatalf("VerifyToken failed: %v", err)
	}

	if claims.UserID != "user_1" || claims.Role != "operator" {
		t.Errorf("unexpected claims: %+v", claims)
	}

	// Wrong secret must fail
	if _, err := VerifyToken("wrong-secret", token); err == nil {
		t.Error("expected VerifyToken with wrong secret to fail")
	}

	// Expired token must fail
	expiredToken, _, err := SignToken(secret, "user_1", "operator@agentvault.local", "operator", -time.Minute)
	if err != nil {
		t.Fatalf("SignToken expired failed: %v", err)
	}
	if _, err := VerifyToken(secret, expiredToken); err == nil {
		t.Error("expected expired token to fail verification")
	}
}
