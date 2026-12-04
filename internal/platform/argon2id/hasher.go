// Package argon2id hashes passwords with argon2id (ADR-0003), encoding each
// hash in the PHC string format so its parameters travel with it.
package argon2id

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"

	"golang.org/x/crypto/argon2"
)

// Params are the argon2id cost settings.
type Params struct {
	Memory  uint32 // KiB
	Time    uint32
	Threads uint8
	SaltLen int
	KeyLen  uint32
}

// DefaultParams follow the OWASP minimum recommendation for argon2id.
var DefaultParams = Params{Memory: 19 * 1024, Time: 2, Threads: 1, SaltLen: 16, KeyLen: 32}

type Hasher struct {
	p     Params
	slots chan struct{}
}

// New returns a Hasher that runs at most maxConcurrent hashes at once, so
// peak memory stays near maxConcurrent × p.Memory however many requests
// arrive. Callers beyond the limit wait their turn.
func New(p Params, maxConcurrent int) *Hasher {
	if maxConcurrent < 1 {
		maxConcurrent = 1
	}
	return &Hasher{p: p, slots: make(chan struct{}, maxConcurrent)}
}

// Hash returns $argon2id$v=19$m=…,t=…,p=…$salt$key with base64 (raw, std)
// parts. It returns ctx's error if ctx ends while waiting for a free slot.
func (h *Hasher) Hash(ctx context.Context, password string) (string, error) {
	select {
	case h.slots <- struct{}{}:
		defer func() { <-h.slots }()
	case <-ctx.Done():
		return "", fmt.Errorf("argon2id: wait for a hashing slot: %w", ctx.Err())
	}
	salt := make([]byte, h.p.SaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("argon2id: salt: %w", err)
	}
	key := argon2.IDKey([]byte(password), salt, h.p.Time, h.p.Memory, h.p.Threads, h.p.KeyLen)
	b64 := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, h.p.Memory, h.p.Time, h.p.Threads, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}
