// Package config loads process configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HTTPAddr    string
	DatabaseURL string
	// JWTSecret signs the access tokens (HS256).
	JWTSecret []byte
	// RateLimitPerIP and RateLimitPerEmail cap the attempts of each
	// rate-limited Identity flow per client IP and per normalized email.
	RateLimitPerIP    RateLimit
	RateLimitPerEmail RateLimit
}

// RateLimit allows Limit attempts per Window.
type RateLimit struct {
	Limit  int
	Window time.Duration
}

// Default rate limits: an IP may be shared (NAT, offices), an email is one
// person, so the email quota is the tighter one.
var (
	DefaultRateLimitPerIP    = RateLimit{Limit: 20, Window: 15 * time.Minute}
	DefaultRateLimitPerEmail = RateLimit{Limit: 5, Window: 15 * time.Minute}
)

// FromEnv reads HTTP_ADDR (default ":8080"), DATABASE_URL (required),
// JWT_SECRET (required), RATE_LIMIT_PER_IP (default "20/15m") and
// RATE_LIMIT_PER_EMAIL (default "5/15m"). A rate limit is written
// "<attempts>/<window>", the window as a Go duration such as 15m or 1h.
func FromEnv() (Config, error) {
	cfg := Config{
		HTTPAddr:    os.Getenv("HTTP_ADDR"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   []byte(os.Getenv("JWT_SECRET")),
	}
	if cfg.HTTPAddr == "" {
		cfg.HTTPAddr = ":8080"
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("config: DATABASE_URL is required")
	}
	if len(cfg.JWTSecret) == 0 {
		return Config{}, errors.New("config: JWT_SECRET is required")
	}
	var err error
	if cfg.RateLimitPerIP, err = rateLimitFromEnv("RATE_LIMIT_PER_IP", DefaultRateLimitPerIP); err != nil {
		return Config{}, err
	}
	if cfg.RateLimitPerEmail, err = rateLimitFromEnv("RATE_LIMIT_PER_EMAIL", DefaultRateLimitPerEmail); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func rateLimitFromEnv(name string, def RateLimit) (RateLimit, error) {
	raw := os.Getenv(name)
	if raw == "" {
		return def, nil
	}
	r, err := ParseRateLimit(raw)
	if err != nil {
		return RateLimit{}, fmt.Errorf("config: %s: %w", name, err)
	}
	return r, nil
}

// ParseRateLimit reads "<attempts>/<window>", e.g. "5/15m". Both parts must be positive.
func ParseRateLimit(s string) (RateLimit, error) {
	rawLimit, rawWindow, ok := strings.Cut(s, "/")
	if !ok {
		return RateLimit{}, fmt.Errorf("%q is not <attempts>/<window>, e.g. 5/15m", s)
	}
	limit, err := strconv.Atoi(rawLimit)
	if err != nil || limit < 1 {
		return RateLimit{}, fmt.Errorf("%q: attempts must be a positive integer", s)
	}
	window, err := time.ParseDuration(rawWindow)
	if err != nil || window <= 0 {
		return RateLimit{}, fmt.Errorf("%q: window must be a positive duration, e.g. 15m", s)
	}
	return RateLimit{Limit: limit, Window: window}, nil
}
