package vault

import "testing"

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
