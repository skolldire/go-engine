// Package cache implements generic cache-aside with process-local load coalescing.
package cache

import (
	"context"
	"errors"
	"time"

	"golang.org/x/sync/singleflight"
)

// ErrInvalidConfig identifies invalid settings.
var ErrInvalidConfig = errors.New("invalid cache configuration")

// ErrInvalidCall identifies an invalid lookup.
var ErrInvalidCall = errors.New("invalid cache request")

// Config sets entry lifetime and the shared load deadline.
type Config struct {
	TTL         time.Duration
	LoadTimeout time.Duration
}

// ConfigError names an invalid setting.
type ConfigError struct{ Field string }

func (e *ConfigError) Error() string { return "cache: " + e.Field + " must be set" }
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// DefaultConfig caches values for one minute and bounds loads to five seconds.
func DefaultConfig() Config {
	return Config{TTL: time.Minute, LoadTimeout: 5 * time.Second}
}

// Validate checks the entry lifetime and load timeout.
func (c Config) Validate() error {
	if c.TTL <= 0 {
		return &ConfigError{Field: "TTL"}
	}
	if c.LoadTimeout <= 0 {
		return &ConfigError{Field: "LoadTimeout"}
	}
	return nil
}

// Store distinguishes a cache miss from a backend failure.
type Store[V any] interface {
	Get(context.Context, string) (V, bool, error)
	Put(context.Context, string, V, time.Duration) error
}

// Dependencies supplies the application-owned store.
type Dependencies[V any] struct{ Store Store[V] }

// Cache shares loads across callers using the same instance.
type Cache[V any] struct {
	store Store[V]
	cfg   Config
	loads singleflight.Group
}

type loadedValue[V any] struct{ value V }

// New validates the configuration and borrows the store.
func New[V any](cfg Config, deps Dependencies[V]) (*Cache[V], error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if deps.Store == nil {
		return nil, &ConfigError{Field: "Store"}
	}
	return &Cache[V]{store: deps.Store, cfg: cfg}, nil
}

// GetOrLoad reads the cache or shares one load per key until it completes.
func (c *Cache[V]) GetOrLoad(ctx context.Context, key string, load func(context.Context) (V, error)) (V, error) {
	var zero V
	if ctx == nil || key == "" || load == nil {
		return zero, ErrInvalidCall
	}
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	if value, found, err := c.store.Get(ctx, key); err != nil || found {
		return value, err
	}
	result := c.loads.DoChan(key, func() (any, error) {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), c.cfg.LoadTimeout)
		defer cancel()
		if value, found, err := c.store.Get(ctx, key); err != nil || found {
			return loadedValue[V]{value}, err
		}
		value, err := load(ctx)
		if err != nil {
			return nil, err
		}
		if err := c.store.Put(ctx, key, value, c.cfg.TTL); err != nil {
			return nil, err
		}
		return loadedValue[V]{value}, nil
	})
	select {
	case result := <-result:
		if result.Err != nil {
			return zero, result.Err
		}
		return result.Val.(loadedValue[V]).value, nil
	case <-ctx.Done():
		return zero, ctx.Err()
	}
}
