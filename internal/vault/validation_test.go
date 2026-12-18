package vault

import (
	"strings"
	"testing"
)

func TestValidateKey(t *testing.T) {
	if err := validateKey("demo/token"); err != nil {
		t.Errorf("demo/token should be accepted, got %v", err)
	}

	for _, key := range []string{"", "/demo", "demo token", "démo"} {
		if err := validateKey(key); err == nil {
			t.Errorf("expected %q to be rejected", key)
		}
	}
}

func TestValidateValue(t *testing.T) {
	maxValue := strings.Repeat("é", 32_768)

	for _, value := range []string{"example-secret", " café\n", maxValue} {
		if err := validateValue(value); err != nil {
			t.Errorf("expected a valid value of %d bytes, got %v", len(value), err)
		}
	}

	for _, value := range []string{"", "a\x00b", "\xff", maxValue + "a"} {
		if err := validateValue(value); err == nil {
			t.Errorf("expected an invalid value of %d bytes to be rejected", len(value))
		}
	}
}

func TestValidateKeyLength(t *testing.T) {
	maxKey := strings.Repeat("a", 128)

	if err := validateKey(maxKey); err != nil {
		t.Errorf("128-character key should pass, got %v", err)
	}

	if err := validateKey(maxKey + "a"); err != ErrInvalidKey {
		t.Errorf("129-character key should return ErrInvalidKey, got %v", err)
	}
}
