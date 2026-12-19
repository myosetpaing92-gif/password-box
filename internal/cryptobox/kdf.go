package cryptobox

import (
	"errors"

	"golang.org/x/crypto/argon2"
)

var ErrInvalidSaltLength = errors.New("salt must be 16 bytes")

func DeriveKey(password, salt []byte) ([]byte, error) {
	if len(salt) != 16 {
		return nil, ErrInvalidSaltLength
	}

	key := argon2.IDKey(password, salt, 3, 64*1024, 4, 32)
	return key, nil
}
