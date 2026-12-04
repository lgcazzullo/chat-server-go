package domain

import (
	"errors"
	"unicode/utf8"
)

const (
	minPasswordLength = 8
	maxPasswordLength = 128
)

var errInvalidPassword = errors.New("must be 8-128 characters")

// ValidatePassword applies the password policy: 8 to 128 characters.
func ValidatePassword(p string) error {
	if n := utf8.RuneCountInString(p); n < minPasswordLength || n > maxPasswordLength {
		return errInvalidPassword
	}
	return nil
}
