package cryptobox

import (
	"bytes"
	"crypto/rand"
	"testing"
)

func TestEncryptionRoundTrip(t *testing.T) {
	key, err := DeriveKey([]byte("test master password"), []byte("0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	defer clear(key)

	nonce := make([]byte, 24)
	if _, err := rand.Read(nonce); err != nil {
		t.Fatal(err)
	}

	plaintext := []byte("example-secret")
	header := []byte("test vault header")

	ciphertext, err := Encrypt(key, nonce, plaintext, header)
	if err != nil {
		t.Fatal(err)
	}

	got, err := Decrypt(key, nonce, ciphertext, header)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, plaintext) {
		t.Error("decryption did not return the original bytes")
	}
	changedHeader := []byte("changed vault header")
	got, err = Decrypt(key, nonce, ciphertext, changedHeader)

	if err != ErrAuthentication {
		t.Fatalf("changed header error = %v, want ErrAuthentication", err)
	}
	if got != nil {
		t.Error("expected no plaintext when authentication fails")
	}
	changedCiphertext := bytes.Clone(ciphertext)
	changedCiphertext[0] ^= 1

	got, err = Decrypt(key, nonce, changedCiphertext, header)
	if err != ErrAuthentication {
		t.Fatalf("changed ciphertext error = %v, want ErrAuthentication", err)
	}
	if got != nil {
		t.Error("expected no plaintext when ciphertext authentication fails")
	}

	wrongKey, err := DeriveKey(
		[]byte("a different master password"),
		[]byte("0123456789abcdef"),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer clear(wrongKey)

	got, err = Decrypt(wrongKey, nonce, ciphertext, header)
	if err != ErrAuthentication {
		t.Fatalf("wrong password error = %v, want ErrAuthentication", err)
	}
	if got != nil {
		t.Error("expected no plaintext when using the wrong password")
	}
}
