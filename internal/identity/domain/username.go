package domain

import (
	"errors"
	"regexp"
	"strings"
)

// Username is the public, immutable name other Usuarios find someone by. It
// is stored lower-cased, so uniqueness is case-insensitive (ADR-0002).
type Username string

var (
	usernamePattern    = regexp.MustCompile(`^[a-z0-9_]{3,20}$`)
	errInvalidUsername = errors.New("must be 3-20 characters of a-z, 0-9 or _")
)

// reserved names nobody may register, so no one can pass as the system.
var reserved = map[string]bool{
	"admin": true, "administrator": true, "root": true, "system": true,
	"support": true, "help": true, "staff": true, "moderator": true,
	"security": true, "official": true, "anonymous": true, "everyone": true,
	"null": true, "undefined": true, "auth": true, "users": true,
	"chat": true, "server": true, "noreply": true, "postmaster": true,
	"webmaster": true, "healthz": true,
}

// ParseUsername normalizes raw to lower case and validates it; surrounding
// whitespace is rejected, not trimmed. A well-formed
// but reserved name returns ErrUsernameReserved.
func ParseUsername(raw string) (Username, error) {
	s := strings.ToLower(raw)
	if !usernamePattern.MatchString(s) {
		return "", errInvalidUsername
	}
	if reserved[s] {
		return "", ErrUsernameReserved
	}
	return Username(s), nil
}

func (u Username) String() string { return string(u) }
