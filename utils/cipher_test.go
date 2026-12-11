package utils

import (
	"strings"
	"testing"
)

func TestCipherRoundTrip(t *testing.T) {
	c, err := NewCipher("a-test-secret-that-is-long-enough-123")
	if err != nil {
		t.Fatal(err)
	}
	enc, err := c.Encrypt("portal@123")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(enc, "enc:v1:") || strings.Contains(enc, "portal@123") {
		t.Fatalf("not encrypted: %q", enc)
	}
	if plain, err := c.Decrypt(enc); err != nil || plain != "portal@123" {
		t.Fatalf("Decrypt = %q, %v", plain, err)
	}
	if plain, _ := c.Decrypt("legacy-plain"); plain != "legacy-plain" {
		t.Fatalf("legacy value changed: %q", plain)
	}
	other, _ := NewCipher("another-secret-that-is-long-enough-456")
	if _, err := other.Decrypt(enc); err == nil {
		t.Fatal("decrypted with the wrong key")
	}
}
