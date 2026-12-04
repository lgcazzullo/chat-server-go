package domain

import (
	"errors"
	"net/mail"
	"strings"
)

// Email is a normalized (trimmed, lower-cased) Email de acceso. Two inputs
// that differ only in case are the same Email (ADR-0002).
type Email string

const maxEmailLength = 254

var errInvalidEmail = errors.New("must be a valid email address")

func ParseEmail(raw string) (Email, error) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" || len(s) > maxEmailLength {
		return "", errInvalidEmail
	}
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Address != s || addr.Name != "" {
		return "", errInvalidEmail
	}
	return Email(s), nil
}

func (e Email) String() string { return string(e) }
