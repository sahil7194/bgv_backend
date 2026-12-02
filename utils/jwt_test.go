package utils

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testSecret = "0123456789abcdef0123456789abcdef"

func TestJWTRoundTrip(t *testing.T) {
	m := NewJWTManager(testSecret, "BGV", time.Hour)
	tok, err := m.Generate(42, "a@b.com")
	if err != nil {
		t.Fatal(err)
	}
	claims, err := m.Parse(tok)
	if err != nil {
		t.Fatal(err)
	}
	id, err := claims.UserID()
	if err != nil || id != 42 || claims.Email != "a@b.com" {
		t.Fatalf("unexpected claims: id=%d email=%s err=%v", id, claims.Email, err)
	}
}

func TestJWTRejects(t *testing.T) {
	m := NewJWTManager(testSecret, "BGV", time.Hour)

	t.Run("expired", func(t *testing.T) {
		expired := NewJWTManager(testSecret, "BGV", -time.Minute)
		tok, _ := expired.Generate(1, "a@b.com")
		if _, err := m.Parse(tok); err == nil {
			t.Fatal("expected error for expired token")
		}
	})

	t.Run("wrong secret", func(t *testing.T) {
		other := NewJWTManager("ffffffffffffffffffffffffffffffff", "BGV", time.Hour)
		tok, _ := other.Generate(1, "a@b.com")
		if _, err := m.Parse(tok); err == nil {
			t.Fatal("expected error for wrong secret")
		}
	})

	t.Run("wrong issuer", func(t *testing.T) {
		other := NewJWTManager(testSecret, "OTHER", time.Hour)
		tok, _ := other.Generate(1, "a@b.com")
		if _, err := m.Parse(tok); err == nil {
			t.Fatal("expected error for wrong issuer")
		}
	})

	t.Run("alg none", func(t *testing.T) {
		tok := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.RegisteredClaims{
			Subject: "1", Issuer: "BGV", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		})
		s, _ := tok.SignedString(jwt.UnsafeAllowNoneSignatureType)
		if _, err := m.Parse(s); err == nil {
			t.Fatal("expected error for alg none")
		}
	})
}

func TestPasswordHash(t *testing.T) {
	h, err := HashPassword("test@123")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(h, "test@123") || CheckPassword(h, "wrong") {
		t.Fatal("password check mismatch")
	}
}
