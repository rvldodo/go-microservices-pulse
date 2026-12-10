package config

import (
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"
)

type Config struct {
	Service         string
	Env             string
	HTTPAddr        string
	DatabaseURL     string
	IdentityURL     string
	LogLevel        slog.Level
	ShutdownTimeout time.Duration
}

type Need int

const (
	Database Need = iota
	Identity
)

func Load(service, addr string, getenv func(string) string, needs ...Need) (Config, error) {
	c := Config{
		Service:     service,
		Env:         or(getenv("PULSE_ENV"), "dev"),
		HTTPAddr:    or(getenv("HTTP_ADDR"), addr),
		DatabaseURL: getenv("DATABASE_URL"),
		IdentityURL: getenv("IDENTITY_URL"),
	}

	var errs []error
	if err := c.LogLevel.UnmarshalText([]byte(or(getenv("LOG_LEVEL"), "info"))); err != nil {
		errs = append(errs, fmt.Errorf("LOG_LEVEL: %w", err))
	}
	d, err := time.ParseDuration(or(getenv("SHUTDOWN_TIMEOUT"), "10s"))
	if err != nil {
		errs = append(errs, fmt.Errorf("SHUTDOWN_TIMEOUT: %w", err))
	}
	c.ShutdownTimeout = d
	switch c.Env {
	case "dev":
		c.DatabaseURL = or(c.DatabaseURL, "postgres://pulse:pulse@localhost:5432/"+service)
		c.IdentityURL = or(c.IdentityURL, "http://localhost:8081")
	case "prod":
		if c.DatabaseURL == "" && slices.Contains(needs, Database) {
			errs = append(errs, errors.New("DATABASE_URL is required in prod"))
		}
		if c.IdentityURL == "" && slices.Contains(needs, Identity) {
			errs = append(errs, errors.New("IDENTITY_URL is required in prod"))
		}
	default:
		errs = append(errs, fmt.Errorf("PULSE_ENV: %q is not dev or prod", c.Env))
	}
	return c, errors.Join(errs...)
}

func or(v, def string) string {
	if v == "" {
		return def
	}
	return v
}
