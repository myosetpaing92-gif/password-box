package vault

import (
	"errors"
	"strings"
	"unicode/utf8"
)

var ErrInvalidKey = errors.New("invalid entry key")

func validateKey(key string) error {
	if len(key) < 1 || len(key) > 128 {
		return ErrInvalidKey
	}

	for i := 0; i < len(key); i++ {
		ch := key[i]
		isLetter := ('a' <= ch && ch <= 'z') || ('A' <= ch && ch <= 'Z')
		isDigit := '0' <= ch && ch <= '9'

		if isLetter || isDigit {
			continue
		}

		if i > 0 && (ch == '.' || ch == '_' || ch == '/' || ch == '-') {
			continue
		}

		return ErrInvalidKey
	}

	return nil
}

var ErrInvalidValue = errors.New("invalid entry value")

func validateValue(value string) error {
	if len(value) < 1 || len(value) > 65_536 {
		return ErrInvalidValue
	}
	if !utf8.ValidString(value) || strings.ContainsRune(value, '\x00') {
		return ErrInvalidValue
	}
	return nil
}
