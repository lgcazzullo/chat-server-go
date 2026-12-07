// Package config loads process configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"net/netip"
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
	// TrustedProxies are the IPs and CIDRs of the reverse proxies whose
	// X-Forwarded-For header names the client. None by default.
	TrustedProxies []string
	// MailDir, when set, makes the server write each mail as a JSON file
	// into this directory instead of logging it. Empty means log.
	MailDir string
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
// RATE_LIMIT_PER_EMAIL (default "5/15m"), TRUSTED_PROXIES (default none) and
// MAIL_DIR (default none: mails go to the log).
// A rate limit is written "<attempts>/<window>", the window as a Go duration
// such as 15m or 1h. TRUSTED_PROXIES is a comma-separated list of IPs and
// CIDRs, such as "10.0.0.0/8,192.168.1.10".
func FromEnv() (Config, error) {
	cfg := Config{
		HTTPAddr:    os.Getenv("HTTP_ADDR"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   []byte(os.Getenv("JWT_SECRET")),
		MailDir:     os.Getenv("MAIL_DIR"),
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
	if cfg.TrustedProxies, err = ParseTrustedProxies(os.Getenv("TRUSTED_PROXIES")); err != nil {
		return Config{}, fmt.Errorf("config: TRUSTED_PROXIES: %w", err)
	}
	return cfg, nil
}

// ParseTrustedProxies reads a comma-separated list of IPs and CIDRs; empty
// means none.
func ParseTrustedProxies(s string) ([]string, error) {
	var proxies []string
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if _, err := netip.ParsePrefix(p); err != nil {
			if _, err := netip.ParseAddr(p); err != nil {
				return nil, fmt.Errorf("%q is neither an IP nor a CIDR", p)
			}
		}
		proxies = append(proxies, p)
	}
	return proxies, nil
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
