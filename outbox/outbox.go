// Package outbox defines transaction-bound event writing and an explicit dispatch loop.
package outbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"
)

var (
	// ErrInvalidConfig classifies rejected configuration.
	ErrInvalidConfig = errors.New("invalid outbox configuration")
	// ErrInvalidEvent classifies malformed event input.
	ErrInvalidEvent = errors.New("invalid outbox event")
	// ErrConflict classifies a duplicate key associated with a different event or request.
	ErrConflict = errors.New("outbox event payload conflict")
	// ErrStaleOwner indicates that the claim token no longer owns the record.
	ErrStaleOwner = errors.New("outbox lease is no longer owned")
	// ErrLeaseExpired indicates a lease whose deadline has passed.
	ErrLeaseExpired = errors.New("outbox lease expired")
	// ErrPublishUnknown indicates a broker outcome that cannot safely be reported as success or failure.
	ErrPublishUnknown = errors.New("outbox publication outcome unknown")
	// ErrMaxAttempts indicates an event that exhausted its publish attempt budget.
	ErrMaxAttempts = errors.New("outbox publication attempt budget exhausted")
)

// Config holds settings for the operation.
type Config struct {
	BatchSize      int           `mapstructure:"batch_size" json:"batch_size"`
	MaxAttempts    int           `mapstructure:"max_attempts" json:"max_attempts"`
	LeaseDuration  time.Duration `mapstructure:"lease_duration" json:"lease_duration"`
	LeaseMargin    time.Duration `mapstructure:"lease_margin" json:"lease_margin"`
	PublishTimeout time.Duration `mapstructure:"publish_timeout" json:"publish_timeout"`
	AckTimeout     time.Duration `mapstructure:"ack_timeout" json:"ack_timeout"`
	PollInterval   time.Duration `mapstructure:"poll_interval" json:"poll_interval"`
	MaxEventBytes  int64         `mapstructure:"max_event_bytes" json:"max_event_bytes"`
}

// ConfigError reports a rejected field and its reason.
type ConfigError struct{ Field, Reason string }

func (e *ConfigError) Error() string { return "outbox " + e.Field + ": " + e.Reason }
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// DefaultConfig returns the default settings for this package.
func DefaultConfig() Config { return Config{PollInterval: time.Second} }

// Validate checks the literal values before using them.
func (c Config) Validate() error {
	for _, field := range []struct {
		name  string
		value int64
	}{
		{"BatchSize", int64(c.BatchSize)}, {"MaxAttempts", int64(c.MaxAttempts)}, {"LeaseDuration", int64(c.LeaseDuration)},
		{"LeaseMargin", int64(c.LeaseMargin)}, {"PublishTimeout", int64(c.PublishTimeout)}, {"AckTimeout", int64(c.AckTimeout)},
		{"PollInterval", int64(c.PollInterval)}, {"MaxEventBytes", c.MaxEventBytes},
	} {
		if field.value <= 0 {
			return &ConfigError{field.name, "must be positive"}
		}
	}
	if c.LeaseMargin >= c.LeaseDuration {
		return &ConfigError{"LeaseMargin", "must be smaller than lease duration"}
	}
	// Strict inequality without adding durations or multiplying by BatchSize.
	budget := (c.LeaseDuration - c.LeaseMargin - 1) / time.Duration(c.BatchSize)
	if c.PublishTimeout > budget || c.AckTimeout > budget-c.PublishTimeout {
		return &ConfigError{"LeaseDuration", "must exceed the full batch publish and acknowledgement budget plus margin"}
	}
	return nil
}

// Event holds an outgoing notification and ordering metadata.
type Event struct {
	ID, Topic, Key, ContentType string
	Sequence                    uint64
	Body                        []byte
	Headers                     map[string]string
}

// Validate checks the literal values before using them.
func (e Event) Validate(maxBytes int64) error {
	if len(e.ID) == 0 || len(e.ID) > 256 || e.Topic == "" || len(e.Headers) > 64 || int64(len(e.Body)) > maxBytes {
		return ErrInvalidEvent
	}
	remaining := maxBytes - int64(len(e.Body))
	for key, value := range e.Headers {
		if len(key) == 0 || len(key) > 128 || !utf8.ValidString(key) || !utf8.ValidString(value) || int64(len(key)) > remaining {
			return ErrInvalidEvent
		}
		remaining -= int64(len(key))
		if int64(len(value)) > remaining {
			return ErrInvalidEvent
		}
		remaining -= int64(len(value))
	}
	return nil
}

// Writer appends events in the caller transaction.
type Writer interface {
	Append(context.Context, Event) error
}

// AppendJSON encodes a Go value and appends it through the transaction-bound
// writer. It uses the caller's event metadata and replaces Body and ContentType.
func AppendJSON(ctx context.Context, writer Writer, event Event, payload any) error {
	if ctx == nil || writer == nil {
		return &ConfigError{"Writer", "requires a context and transaction-bound writer"}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return errors.Join(ErrInvalidEvent, err)
	}
	event.Body, event.ContentType = body, "application/json"
	return writer.Append(ctx, event)
}

// Leased holds a claimed event and the token required to change its state.
type Leased struct {
	Event     Event
	Token     string
	Attempt   int
	ExpiresAt time.Time
}

// Store implements the backing operations for the selected dialect.
type Store interface {
	Claim(context.Context, int) ([]Leased, error)
	Ack(context.Context, string) error
	Fail(context.Context, string, error, time.Time) error
	LeaseDuration() time.Duration
	Park(context.Context, string, error) error
}

// Publisher sends outbox events through the application broker.
type Publisher interface {
	Publish(context.Context, Event) error
}

// PublisherFunc adapts an application-supplied broker call to Publisher.
type PublisherFunc func(context.Context, Event) error

// Publish calls the supplied broker function.
func (f PublisherFunc) Publish(ctx context.Context, event Event) error { return f(ctx, event) }

// Dependencies contains the store and publisher supplied by the application.
type Dependencies struct {
	Store       Store
	Publisher   Publisher
	NextAttempt func(attempt int, err error) (next time.Time, terminal bool)
}

// Dispatch owns its polling loop for the lifetime of ctx. It publishes one
// event at a time and acknowledges only while its fenced lease is valid.
func Dispatch(ctx context.Context, cfg Config, deps Dependencies) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	if ctx == nil || deps.Store == nil || deps.Publisher == nil || deps.NextAttempt == nil {
		return &ConfigError{"Dependencies", "require a context, store, publisher and next-attempt policy"}
	}
	if deps.Store.LeaseDuration() != cfg.LeaseDuration {
		return &ConfigError{"LeaseDuration", "must match the store lease duration"}
	}
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		// Local monotonic time gives a conservative request budget. The store
		// independently fences all writes against database time.
		leaseEnds := time.Now().Add(cfg.LeaseDuration)
		claimCtx, cancel := context.WithTimeout(ctx, cfg.AckTimeout)
		items, err := deps.Store.Claim(claimCtx, cfg.BatchSize)
		cancel()
		if err != nil {
			return err
		}
		if len(items) > cfg.BatchSize {
			return &ConfigError{"Store", "returned more than the requested batch size"}
		}
		if len(items) == 0 {
			wait := time.NewTimer(cfg.PollInterval)
			select {
			case <-wait.C:
			case <-ctx.Done():
				wait.Stop()
				return ctx.Err()
			}
		}
		for _, item := range items {
			if err := dispatchOne(ctx, cfg, deps, item, leaseEnds); err != nil {
				return err
			}
		}
	}
}

func dispatchOne(ctx context.Context, cfg Config, deps Dependencies, item Leased, leaseEnds time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !time.Now().Before(leaseEnds) {
		return ErrLeaseExpired
	}
	err := item.Event.Validate(cfg.MaxEventBytes)
	switch {
	case item.Token == "" || item.Attempt < 1:
		return &ConfigError{"Store", "returned an invalid lease"}
	case err != nil:
		return acknowledge(ctx, cfg.AckTimeout, leaseEnds, func(ctx context.Context) error { return deps.Store.Park(ctx, item.Token, err) })
	case item.Attempt > cfg.MaxAttempts:
		return acknowledge(ctx, cfg.AckTimeout, leaseEnds, func(ctx context.Context) error { return deps.Store.Park(ctx, item.Token, ErrMaxAttempts) })
	}

	publishCtx, cancel := context.WithDeadline(ctx, earliest(time.Now().Add(cfg.PublishTimeout), leaseEnds))
	err = deps.Publisher.Publish(publishCtx, item.Event)
	if publishCtx.Err() != nil {
		err = errors.Join(ErrPublishUnknown, err, publishCtx.Err())
	}
	cancel()
	if ctx.Err() != nil {
		return errors.Join(ctx.Err(), err)
	}
	return acknowledge(ctx, cfg.AckTimeout, leaseEnds, func(ctx context.Context) error {
		if err == nil {
			return deps.Store.Ack(ctx, item.Token)
		}
		if item.Attempt >= cfg.MaxAttempts {
			return deps.Store.Park(ctx, item.Token, err)
		}
		next, terminal := deps.NextAttempt(item.Attempt, err)
		if terminal {
			return deps.Store.Park(ctx, item.Token, err)
		}
		if next.IsZero() {
			return fmt.Errorf("%w: next-attempt policy returned a zero time", ErrInvalidConfig)
		}
		return deps.Store.Fail(ctx, item.Token, err, next.UTC())
	})
}

func acknowledge(ctx context.Context, timeout time.Duration, leaseEnds time.Time, fn func(context.Context) error) error {
	if !time.Now().Before(leaseEnds) {
		return ErrLeaseExpired
	}
	ctx, cancel := context.WithDeadline(ctx, earliest(time.Now().Add(timeout), leaseEnds))
	defer cancel()
	if err := ctx.Err(); err != nil {
		return err
	}
	return fn(ctx)
}

func earliest(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
