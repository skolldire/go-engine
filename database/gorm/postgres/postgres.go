// Package postgres constructs a GORM PostgreSQL dialector over an explicit pool.
package postgres

import (
	"database/sql"
	"errors"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// ErrInvalidConfig identifies rejected dialector settings.
var ErrInvalidConfig = errors.New("invalid GORM PostgreSQL configuration")

// ConfigError identifies a rejected field without echoing its value.
type ConfigError struct{ Field, Reason string }

func (e *ConfigError) Error() string { return "gorm postgres: " + e.Field + ": " + e.Reason }

// Unwrap identifies the local invalid-configuration sentinel.
func (*ConfigError) Unwrap() error { return ErrInvalidConfig }

// Config controls native PostgreSQL statement generation.
type Config struct {
	DisableReturning bool `json:"disable_returning" mapstructure:"disable_returning"`
}

// DefaultConfig enables PostgreSQL's RETURNING support.
func DefaultConfig() Config { return Config{} }

// Validate checks literal settings. Both RETURNING modes are valid.
func (Config) Validate() error { return nil }

// New constructs a PostgreSQL dialector without opening a connection.
func New(db *sql.DB, cfg Config) (gorm.Dialector, error) {
	if db == nil {
		return nil, &ConfigError{"Pool", "must be non-nil"}
	}
	return postgres.New(postgres.Config{Conn: db, WithoutReturning: cfg.DisableReturning}), nil
}
