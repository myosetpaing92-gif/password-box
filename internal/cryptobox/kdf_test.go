package cryptobox

import (
	"bytes"
	"testing"
)

func TestDeriveKey(t *testing.T) {
	password := []byte("test master password")
	salt := []byte("0123456789abcdef")

	first, err := DeriveKey(password, salt)
	if err != nil {
		t.Fatalf("first DeriveKey failed: %v", err)
	}
	if len(first) != 32 {
		t.Fatalf("key length = %d, want 32", len(first))
	}

	second, err := DeriveKey(password, salt)
	if err != nil {
		t.Fatalf("second DeriveKey failed: %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Error("the same password and salt should produce the same key")
	}
}

func TestDeriveKeyRejectsShortSalt(t *testing.T) {
	_, err := DeriveKey([]byte("test master password"), []byte("short"))
	if err != ErrInvalidSaltLength {
		t.Fatalf("got %v, want ErrInvalidSaltLength", err)
	}
}
