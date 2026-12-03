// Package inbox defines the contract for transactional deduplication of inbound events.
package inbox

import (
	"context"
	"errors"
	"time"
)

var (
	// ErrInvalidConfig classifies rejected configuration.
	ErrInvalidConfig = errors.New("invalid inbox configuration")
	// ErrInvalidEvent classifies malformed event input.
	ErrInvalidEvent = errors.New("invalid inbox event")
	// ErrConflict classifies a duplicate key associated with a different event or request.
	ErrConflict = errors.New("inbox fingerprint conflict")
)

// Config holds settings for the operation.
type Config struct {
	Retention   time.Duration `mapstructure:"retention" json:"retention"`
	MaxKeyBytes int           `mapstructure:"max_key_bytes" json:"max_key_bytes"`
}

// ConfigError reports a rejected field and its reason.
type ConfigError struct{ Field, Reason string }

func (e *ConfigError) Error() string { return "inbox " + e.Field + ": " + e.Reason }
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// DefaultConfig returns the default settings for this package.
func DefaultConfig() Config { return Config{MaxKeyBytes: 256} }

// Validate checks the literal values before using them.
func (c Config) Validate() error {
	switch {
	case c.Retention <= 0:
		return &ConfigError{"Retention", "must be positive"}
	case c.MaxKeyBytes <= 0 || c.MaxKeyBytes > 256:
		return &ConfigError{"MaxKeyBytes", "must be in range 1 to 256"}
	default:
		return nil
	}
}

// Store accepts an event once in the same database transaction as its business update.
type Store interface {
	Accept(ctx context.Context, consumerID, eventID, fingerprint string) (fresh bool, err error)
}
