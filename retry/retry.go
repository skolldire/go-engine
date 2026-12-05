package retry

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"time"
)

// Decision selects whether an operation failure is retried, stopped or reconciled.
type Decision string

const (
	// DecisionStop selects the decision stop state or policy value; see its type for semantics.
	DecisionStop Decision = "stop"
	// DecisionRetry selects the decision retry state or policy value; see its type for semantics.
	DecisionRetry Decision = "retry"
	// DecisionReconcile selects the decision reconcile state or policy value; see its type for semantics.
	DecisionReconcile Decision = "reconcile"
	// JitterFull selects the jitter full state or policy value; see its type for semantics.
	JitterFull = "full"
	// JitterNone selects the jitter none state or policy value; see its type for semantics.
	JitterNone = "none"
)

var (
	// ErrInvalidConfig identifies invalid retry configuration. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrInvalidConfig = errors.New("invalid retry configuration")
	// ErrInvalidCall identifies invalid retry call. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrInvalidCall = errors.New("invalid retry call")
	// ErrInvalidDecision identifies invalid retry classifier decision. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrInvalidDecision = errors.New("invalid retry classifier decision")
	// ErrReconciliationRequired identifies retry reconciliation required. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrReconciliationRequired = errors.New("retry reconciliation required")
)

// ConfigError identifies an invalid configuration field without including its supplied value; Unwrap exposes ErrInvalidConfig.
type ConfigError struct {
	// Field identifies the invalid configuration field.
	Field string
	// Reason describes the validation failure without the supplied value.
	Reason string
}

// Error returns the error description without adding caller payloads.
func (e *ConfigError) Error() string { return "retry config: " + e.Field + ": " + e.Reason }

// Unwrap returns the underlying sentinel for errors.Is and errors.As traversal.
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// Config contains explicit construction settings; use DefaultConfig for defaults and Validate for literal validation.
type Config struct {
	// MaxRetries bounds retries under the enclosing configuration contract.
	MaxRetries int
	// InitialBackoff sets the initial backoff duration; validation and zero semantics follow the enclosing configuration.
	InitialBackoff time.Duration
	// MaxBackoff bounds backoff under the enclosing configuration contract.
	MaxBackoff time.Duration
	// TotalTimeout sets the total timeout duration; validation and zero semantics follow the enclosing configuration.
	TotalTimeout time.Duration
	// Multiplier supplies multiplier for Config; the enclosing type defines validation and ownership.
	Multiplier float64
	// Jitter supplies jitter for Config; the enclosing type defines validation and ownership.
	Jitter string
}

// Classifier assigns a policy decision to an operation error. Implementations must be safe for concurrent use when shared.
type Classifier func(error) Decision

type retryAfterError struct {
	err   error
	delay time.Duration
}

func (e *retryAfterError) Error() string { return e.err.Error() }
func (e *retryAfterError) Unwrap() error { return e.err }

// WithRetryAfter attaches a minimum wait to err for an authorized retry.
// A nil error or nonpositive delay is returned unchanged.
func WithRetryAfter(err error, delay time.Duration) error {
	if err == nil || delay <= 0 {
		return err
	}
	return &retryAfterError{err: err, delay: delay}
}

// DefaultConfig returns the documented configuration defaults. Required dependencies and caller-specific fields must still be supplied before construction.
func DefaultConfig() Config {
	return Config{InitialBackoff: 100 * time.Millisecond, MaxBackoff: 10 * time.Second, Multiplier: 2, Jitter: JitterFull}
}

// Validate checks this literal configuration in declaration order without supplying defaults. Invalid fields return the package configuration error.
func (cfg Config) Validate() error {
	switch {
	case cfg.MaxRetries < 0:
		return &ConfigError{"MaxRetries", "must be nonnegative"}
	case cfg.InitialBackoff <= 0:
		return &ConfigError{"InitialBackoff", "must be positive"}
	case cfg.MaxBackoff < cfg.InitialBackoff:
		return &ConfigError{"MaxBackoff", "must be at least InitialBackoff"}
	case cfg.TotalTimeout < 0:
		return &ConfigError{"TotalTimeout", "must be nonnegative"}
	case math.IsNaN(cfg.Multiplier) || math.IsInf(cfg.Multiplier, 0) || cfg.Multiplier < 1:
		return &ConfigError{"Multiplier", "must be finite and at least one"}
	case cfg.Jitter != JitterFull && cfg.Jitter != JitterNone:
		return &ConfigError{"Jitter", "must be full or none"}
	}
	return nil
}

// Do validates and executes typed caller work under the documented policy, preserving the returned value and error causes. Cancellation is cooperative and caller panics propagate.
func Do[T any](ctx context.Context, cfg Config, classify Classifier, operation func(context.Context) (T, error)) (T, error) {
	var value T
	if ctx == nil {
		return value, fmt.Errorf("ctx: %w", ErrInvalidCall)
	}
	if err := cfg.Validate(); err != nil {
		return value, err
	}
	if operation == nil {
		return value, fmt.Errorf("operation: %w", ErrInvalidCall)
	}
	if classify == nil && cfg.MaxRetries > 0 {
		return value, fmt.Errorf("classify: %w", ErrInvalidCall)
	}
	if err := cancellation(ctx, nil); err != nil {
		return value, err
	}
	if cfg.TotalTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, cfg.TotalTimeout)
		defer cancel()
	}
	var last error
	remaining := cfg.MaxRetries
	for {
		if err := cancellation(ctx, last); err != nil {
			return value, err
		}
		value, last = operation(ctx)
		if last == nil {
			return value, nil
		}
		if classify == nil {
			return value, last
		}
		switch classify(last) {
		case DecisionStop:
			return value, last
		case DecisionReconcile:
			return value, errors.Join(ErrReconciliationRequired, last)
		case DecisionRetry:
		default:
			return value, errors.Join(ErrInvalidDecision, last)
		}
		if remaining == 0 {
			return value, last
		}
		if err := cancellation(ctx, last); err != nil {
			return value, err
		}
		delay := backoff(cfg, cfg.MaxRetries-remaining)
		if cfg.Jitter == JitterFull {
			delay = fullJitter(delay, rand.Uint64N)
		}
		var hint *retryAfterError
		hasHint := errors.As(last, &hint)
		if hasHint {
			delay = max(delay, hint.delay)
		}
		if deadline, ok := ctx.Deadline(); ok {
			left := time.Until(deadline)
			if delay > left || hasHint && delay == left {
				return value, last
			}
		}
		if err := wait(ctx, delay); err != nil {
			return value, cancellation(ctx, last)
		}
		remaining--
	}
}

func cancellation(ctx context.Context, last error) error {
	err := ctx.Err()
	if err == nil {
		deadline, ok := ctx.Deadline()
		if !ok || time.Now().Before(deadline) {
			return nil
		}
		err = context.DeadlineExceeded
	}
	return errors.Join(err, context.Cause(ctx), last)
}
func backoff(cfg Config, retry int) time.Duration {
	if retry == 0 || cfg.Multiplier == 1 {
		return cfg.InitialBackoff
	}
	duration := float64(cfg.InitialBackoff) * math.Pow(cfg.Multiplier, float64(retry))
	if duration >= float64(cfg.MaxBackoff) {
		return cfg.MaxBackoff
	}
	return time.Duration(duration)
}
func fullJitter(cap time.Duration, draw func(uint64) uint64) time.Duration {
	if cap <= 0 {
		return 0
	}
	//nolint:gosec // G115: draw(n) is Uint64N(n); its result is at most cap (a positive int64).
	return time.Duration(draw(uint64(cap) + 1))
}
func wait(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
