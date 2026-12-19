package util

import (
	"testing"

	"github.com/google/uuid"
)

func TestHashAndVerifyPassword(t *testing.T) {
	raw := "SecurePass@2026"
	hash, err := HashPassword(raw)
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	if hash == raw {
		t.Fatal("hash must not equal plaintext password")
	}
	if !VerifyPassword(raw, hash) {
		t.Fatal("expected VerifyPassword to return true for matching password")
	}
	if VerifyPassword("WrongPass", hash) {
		t.Fatal("expected VerifyPassword to return false for wrong password")
	}
}

func TestValidatePasswordStrength(t *testing.T) {
	valid := []string{"SecurePass@2026", "Admin#123", "Test!999A"}
	for _, pw := range valid {
		if err := ValidatePasswordStrength(pw); err != nil {
			t.Fatalf("expected %q to pass, got %v", pw, err)
		}
	}

	invalid := []string{"Sh@1", "lowercase@123", "NoDigits@Pass", "NoSpecial123A"}
	for _, pw := range invalid {
		if err := ValidatePasswordStrength(pw); err == nil {
			t.Fatalf("expected %q to fail password strength validation", pw)
		}
	}
}

func TestGenerateAndParseToken(t *testing.T) {
	uid := uuid.New()
	tid := uuid.New()
	secret := "test-secret-key-123456"

	tok, err := GenerateToken(uid, &tid, "ORG_ADMIN", secret, 2)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	claims, err := ParseToken(tok, secret)
	if err != nil {
		t.Fatalf("ParseToken failed: %v", err)
	}
	if claims.UserID != uid {
		t.Fatalf("expected user_id %s, got %s", uid, claims.UserID)
	}
	if claims.TenantID == nil || *claims.TenantID != tid {
		t.Fatalf("expected tenant_id %s, got %v", tid, claims.TenantID)
	}
	if claims.Role != "ORG_ADMIN" {
		t.Fatalf("expected role ORG_ADMIN, got %s", claims.Role)
	}

	if _, err := ParseToken(tok, "wrong-secret"); err == nil {
		t.Fatal("expected ParseToken to fail with wrong secret")
	}
}
