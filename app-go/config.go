package onyx

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/laposa/onyx/app-go/internal/auth"
	"github.com/laposa/onyx/app-go/internal/dotenv"
)

// Config holds everything onyx-go needs to run. Use ConfigFromEnv to read it
// from the environment (and an optional .env file).
type Config struct {
	DBHost     string // ONYX_DB_HOST
	DBPort     string // ONYX_DB_PORT
	DBName     string // ONYX_DB_NAME
	DBUser     string // ONYX_DB_USER
	DBPassword string // ONYX_DB_PASSWORD
	DBSSLMode  string // ONYX_DB_SSLMODE, optional (disable, prefer, require, …)
	DBSchema   string // ONYX_DB_SCHEMA, optional search_path

	// AuthType selects how superusers (non-email usernames) log in:
	// "postgresql" (default) or "flat". ONYX_AUTH_TYPE.
	AuthType       string
	EditorUsername string // ONYX_EDITOR_USERNAME, for AuthType "flat"
	EditorPassword string // ONYX_EDITOR_PASSWORD, for AuthType "flat"

	Listen        string // ONYX_LISTEN, default ":8080"
	SessionSecret string // ONYX_SESSION_SECRET, required, at least 32 characters
	SessionCookie string // ONYX_SESSION_COOKIE, default "OnyxGoSID"
	ProjectDir    string // ONYX_PROJECT_DIR, default "."
}

// ConfigFromEnv loads ".env" from the working directory (without overriding
// variables already set) and reads the configuration from the environment.
func ConfigFromEnv() Config {
	if err := dotenv.Load(".env"); err != nil {
		fmt.Fprintf(os.Stderr, "onyx: reading .env: %v\n", err)
	}
	return Config{
		DBHost:         os.Getenv("ONYX_DB_HOST"),
		DBPort:         os.Getenv("ONYX_DB_PORT"),
		DBName:         os.Getenv("ONYX_DB_NAME"),
		DBUser:         os.Getenv("ONYX_DB_USER"),
		DBPassword:     os.Getenv("ONYX_DB_PASSWORD"),
		DBSSLMode:      os.Getenv("ONYX_DB_SSLMODE"),
		DBSchema:       os.Getenv("ONYX_DB_SCHEMA"),
		AuthType:       os.Getenv("ONYX_AUTH_TYPE"),
		EditorUsername: os.Getenv("ONYX_EDITOR_USERNAME"),
		EditorPassword: os.Getenv("ONYX_EDITOR_PASSWORD"),
		Listen:         os.Getenv("ONYX_LISTEN"),
		SessionSecret:  os.Getenv("ONYX_SESSION_SECRET"),
		SessionCookie:  os.Getenv("ONYX_SESSION_COOKIE"),
		ProjectDir:     os.Getenv("ONYX_PROJECT_DIR"),
	}
}

// withDefaults fills defaults and validates the configuration.
func (c Config) withDefaults() (Config, error) {
	if c.AuthType == "" {
		c.AuthType = auth.TypePostgreSQL
	}
	if c.Listen == "" {
		c.Listen = ":8080"
	}
	if c.SessionCookie == "" {
		c.SessionCookie = "OnyxGoSID"
	}
	if c.ProjectDir == "" {
		c.ProjectDir = "."
	}
	abs, err := filepath.Abs(c.ProjectDir)
	if err != nil {
		return c, err
	}
	c.ProjectDir = abs

	var errs []error
	for name, v := range map[string]string{
		"ONYX_DB_HOST": c.DBHost, "ONYX_DB_NAME": c.DBName, "ONYX_DB_USER": c.DBUser,
	} {
		if v == "" {
			errs = append(errs, fmt.Errorf("%s is required", name))
		}
	}
	if len(c.SessionSecret) < 32 {
		errs = append(errs, errors.New("ONYX_SESSION_SECRET is required and must be at least 32 characters"))
	}
	if c.SessionCookie == "OnyxSID" {
		errs = append(errs, errors.New("ONYX_SESSION_COOKIE must differ from the PHP session cookie OnyxSID"))
	}
	switch c.AuthType {
	case auth.TypePostgreSQL:
	case auth.TypeFlat:
		if c.EditorUsername == "" || c.EditorPassword == "" {
			errs = append(errs, errors.New("ONYX_AUTH_TYPE=flat needs ONYX_EDITOR_USERNAME and ONYX_EDITOR_PASSWORD"))
		}
	default:
		errs = append(errs, fmt.Errorf("ONYX_AUTH_TYPE %q is not supported (postgresql, flat)", c.AuthType))
	}
	return c, errors.Join(errs...)
}
