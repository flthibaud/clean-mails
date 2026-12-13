// Package config reads the application configuration from environment variables.
package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
)

// Config holds every runtime setting of the application.
type Config struct {
	// Addr is the address the HTTP server listens on.
	Addr string
	// BaseURL is the public URL of the app, used to build OAuth redirect URIs.
	BaseURL string
	// DataDir holds the SQLite database.
	DataDir string
	// LogLevel is one of debug, info, warn, error.
	LogLevel slog.Level

	// TokenKey is the 32-byte AES key used to encrypt OAuth tokens at rest.
	TokenKey []byte

	Google OAuthClient
	MS     OAuthClient
}

// OAuthClient holds the credentials of an OAuth application.
type OAuthClient struct {
	ClientID     string
	ClientSecret string
}

// Configured reports whether both the client ID and secret are set.
func (c OAuthClient) Configured() bool {
	return c.ClientID != "" && c.ClientSecret != ""
}

// ErrMissingKey is returned when TOKEN_ENCRYPTION_KEY is not set.
var ErrMissingKey = errors.New("TOKEN_ENCRYPTION_KEY is not set: generate one with `openssl rand -base64 32` (or `make env`)")

// Load reads the configuration from the environment.
func Load() (Config, error) {
	cfg := Config{
		Addr:    getenv("ADDR", "127.0.0.1:3000"),
		BaseURL: strings.TrimRight(getenv("BASE_URL", "http://localhost:3000"), "/"),
		DataDir: getenv("DATA_DIR", "./data"),
		Google: OAuthClient{
			ClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
			ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		},
		MS: OAuthClient{
			ClientID:     os.Getenv("MS_CLIENT_ID"),
			ClientSecret: os.Getenv("MS_CLIENT_SECRET"),
		},
	}

	if err := cfg.LogLevel.UnmarshalText([]byte(getenv("LOG_LEVEL", "info"))); err != nil {
		return Config{}, fmt.Errorf("LOG_LEVEL: %w", err)
	}

	rawKey := os.Getenv("TOKEN_ENCRYPTION_KEY")
	if rawKey == "" {
		return Config{}, ErrMissingKey
	}
	key, err := base64.StdEncoding.DecodeString(rawKey)
	if err != nil {
		return Config{}, fmt.Errorf("TOKEN_ENCRYPTION_KEY is not valid base64: %w", err)
	}
	if len(key) != 32 {
		return Config{}, fmt.Errorf("TOKEN_ENCRYPTION_KEY must decode to 32 bytes, got %d", len(key))
	}
	cfg.TokenKey = key

	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
