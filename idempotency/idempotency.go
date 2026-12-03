// Package idempotency defines the contract for short, transactional request deduplication.
package idempotency

import (
	"context"
	"errors"
	"time"
)

var (
	// ErrInvalidConfig classifies rejected configuration.
	ErrInvalidConfig = errors.New("invalid idempotency configuration")
	// ErrInvalidRequest classifies a malformed request.
	ErrInvalidRequest = errors.New("invalid idempotency request")
	// ErrConflict classifies a duplicate key associated with a different event or request.
	ErrConflict = errors.New("idempotency fingerprint conflict")
	// ErrInProgress indicates an active claim.
	ErrInProgress = errors.New("idempotency request in progress")
	// ErrUncertain indicates an unknown operation outcome.
	ErrUncertain = errors.New("idempotency outcome uncertain")
	// ErrNotFound indicates an absent reservation.
	ErrNotFound = errors.New("idempotency record not found")
	// ErrStaleOwner indicates that the claim token no longer owns the record.
	ErrStaleOwner = errors.New("idempotency claim is no longer owned")
	// ErrResponseTooLarge indicates a response that exceeds the storage limit.
	ErrResponseTooLarge = errors.New("idempotency response too large")
)

const (
	// StateInProgress indicates a claimed request awaiting completion.
	StateInProgress = "in_progress"
	// StateCompleted marks requests with a stored result.
	StateCompleted = "completed"
	// StateUncertain marks requests with an unknown outcome.
	StateUncertain = "uncertain"
)

// Config holds settings for the operation.
type Config struct {
	Retention        time.Duration `mapstructure:"retention" json:"retention"`
	MaxResponseBytes int64         `mapstructure:"max_response_bytes" json:"max_response_bytes"`
}

// ConfigError reports a rejected field and its reason.
type ConfigError struct {
	Field  string
	Reason string
}

func (e *ConfigError) Error() string { return "idempotency " + e.Field + ": " + e.Reason }
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// DefaultConfig leaves required application budgets for the caller to supply.
func DefaultConfig() Config { return Config{} }

// Validate checks the literal values before using them.
func (c Config) Validate() error {
	if c.Retention <= 0 {
		return &ConfigError{"Retention", "must be positive"}
	}
	if c.MaxResponseBytes <= 0 {
		return &ConfigError{"MaxResponseBytes", "must be positive"}
	}
	return nil
}

// Request identifies a request by key and fingerprint.
type Request struct{ Scope, Key, Fingerprint string }

// Validate checks the literal values before using them.
func (r Request) Validate() error {
	for _, field := range []struct{ name, value string }{{"Scope", r.Scope}, {"Key", r.Key}, {"Fingerprint", r.Fingerprint}} {
		if len(field.value) == 0 || len(field.value) > 256 {
			return errors.Join(ErrInvalidRequest, errors.New(field.name+" must contain 1 to 256 bytes"))
		}
	}
	return nil
}

// Record contains the stored result and state for a claim.
type Record struct {
	Request   Request
	State     string
	Version   uint64
	Response  []byte
	ExpiresAt time.Time
}

// Claim records whether a request was newly reserved and its current state.
type Claim struct {
	Record   Record
	Token    string
	Acquired bool
}

// Store borrows the application's current database transaction. The caller commits completed work atomically.
type Store interface {
	Claim(context.Context, Request) (Claim, error)
	Complete(context.Context, string, []byte) error
	MarkUncertain(context.Context, string) error
	Lookup(context.Context, Request) (Record, error)
}
