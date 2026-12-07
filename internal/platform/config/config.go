// Package config loads process configuration from environment variables.
package config

import (
	"errors"
	"os"
)

type Config struct {
	HTTPAddr    string
	DatabaseURL string
	// JWTSecret signs the access tokens (HS256).
	JWTSecret []byte
}

// FromEnv reads HTTP_ADDR (default ":8080"), DATABASE_URL (required) and
// JWT_SECRET (required).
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
	return cfg, nil
}
