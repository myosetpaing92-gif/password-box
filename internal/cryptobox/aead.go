package cryptobox

import (
	"errors"

	"golang.org/x/crypto/chacha20poly1305"
)

var (
	ErrInvalidNonceLength = errors.New("nonce must be 24 bytes")
	ErrAuthentication     = errors.New("vault authentication failed")
)

// Encrypt requires a fresh random nonce for each call with the same key.
func Encrypt(key, nonce, plaintext, associatedData []byte) ([]byte, error) {
	if len(nonce) != chacha20poly1305.NonceSizeX {
		return nil, ErrInvalidNonceLength
	}
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, err
	}

	return aead.Seal(nil, nonce, plaintext, associatedData), nil
}

func Decrypt(key, nonce, ciphertext, associatedData []byte) ([]byte, error) {
	if len(nonce) != chacha20poly1305.NonceSizeX {
		return nil, ErrInvalidNonceLength
	}
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, err
	}

	plaintext, err := aead.Open(nil, nonce, ciphertext, associatedData)
	if err != nil {
		return nil, ErrAuthentication
	}
	return plaintext, nil
}
