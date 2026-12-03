// Package redis shares token bucket budgets across Redis clients.
package redis

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"math"
	"strconv"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

var (
	// ErrInvalidConfig identifies an invalid limiter setting.
	ErrInvalidConfig = errors.New("invalid Redis rate limit configuration")
	// ErrInvalidCall identifies an invalid admission request.
	ErrInvalidCall = errors.New("invalid Redis rate limit request")
)

// Leave room for the Redis clock when adding credit to a Lua number.
const maxBurstWindowMicros = 1 << 52

//go:embed bucket.lua
var bucketSource string

var bucket = goredis.NewScript(bucketSource)

// Config defines the budget shared by clients using the same namespace.
type Config struct {
	Namespace      string
	RefillInterval time.Duration // Time to earn one token, in whole microseconds.
	Burst          int
}

// DefaultConfig returns a budget of one token per second with a burst of one.
func DefaultConfig() Config {
	return Config{Namespace: "default", RefillInterval: time.Second, Burst: 1}
}

// ConfigError identifies an invalid configuration field.
type ConfigError struct {
	Field  string
	Reason string
}

func (e *ConfigError) Error() string { return "redis rate limit " + e.Field + ": " + e.Reason }
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// Validate checks the namespace and budget.
func (c Config) Validate() error {
	if c.Namespace == "" {
		return &ConfigError{Field: "Namespace", Reason: "is required"}
	}
	if c.RefillInterval < time.Microsecond || c.RefillInterval%time.Microsecond != 0 {
		return &ConfigError{Field: "RefillInterval", Reason: "must be a positive whole number of microseconds"}
	}
	if c.Burst < 1 || int64(c.Burst) > maxBurstWindowMicros/c.RefillInterval.Microseconds() {
		return &ConfigError{Field: "Burst", Reason: "must be positive and keep the refill window within Redis precision"}
	}
	return nil
}

// Dependencies contains a Redis script client owned by the caller.
type Dependencies struct {
	Client goredis.Scripter
}

// Decision reports admission or how long until this cost can be tried again.
type Decision struct {
	Allowed    bool
	RetryAfter time.Duration
}

// Limiter shares a budget through Redis for each key in its namespace.
type Limiter struct {
	client         goredis.Scripter
	keyPrefix      string
	burst          int
	intervalMicros int64
	capacityMicros int64
}

// New validates the budget and borrows the client.
func New(cfg Config, deps Dependencies) (*Limiter, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if deps.Client == nil {
		return nil, &ConfigError{Field: "Client", Reason: "is required"}
	}
	interval := cfg.RefillInterval.Microseconds()
	return &Limiter{
		client:         deps.Client,
		keyPrefix:      "go-engine:ratelimit:" + strconv.Itoa(len(cfg.Namespace)) + ":" + cfg.Namespace + ":",
		burst:          cfg.Burst,
		intervalMicros: interval,
		capacityMicros: int64(cfg.Burst) * interval,
	}, nil
}

// Allow consumes cost tokens if available. Redis failures are returned as errors.
func (l *Limiter) Allow(ctx context.Context, key string, cost int) (Decision, error) {
	if ctx == nil || key == "" || cost < 1 || cost > l.burst {
		return Decision{}, ErrInvalidCall
	}
	if err := ctx.Err(); err != nil {
		return Decision{}, err
	}
	retryMicros, err := bucket.Run(ctx, l.client, []string{l.keyPrefix + key},
		l.capacityMicros, int64(cost)*l.intervalMicros).Int64()
	if err != nil {
		return Decision{}, fmt.Errorf("check Redis rate limit: %w", err)
	}
	if retryMicros < 0 || retryMicros > math.MaxInt64/int64(time.Microsecond) {
		return Decision{}, errors.New("invalid retry delay returned by Redis rate limiter")
	}
	return Decision{
		Allowed:    retryMicros == 0,
		RetryAfter: time.Duration(retryMicros) * time.Microsecond,
	}, nil
}
