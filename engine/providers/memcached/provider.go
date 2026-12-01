// Package memcached opens the adapter selected by a named configuration instance.
package memcached

import (
	"context"

	"github.com/skolldire/go-engine/config"
	adapter "github.com/skolldire/go-engine/database/memcached/native"
	"github.com/skolldire/go-engine/engine"
)

// ConfigKey identifies the section containing named instances.
const ConfigKey = "memcached"

// Config selects one instance by alias.
type Config struct{ Instance string }

// ConfigError reports rejected provider input.
type ConfigError = engine.ConfigError

// DefaultConfig selects the default alias.
func DefaultConfig() Config { return Config{Instance: "default"} }

// Validate checks the alias is present.
func (c Config) Validate() error {
	if c.Instance == "" {
		return &ConfigError{Field: "Instance", Reason: "is required"}
	}
	return nil
}

// Open decodes an instance over adapter defaults and constructs the adapter.
func Open(ctx context.Context, snapshot *config.Snapshot, cfg Config, deps adapter.Dependencies) (*adapter.Client, error) {
	if ctx == nil || snapshot == nil {
		return nil, &ConfigError{Field: "Input", Reason: "context and snapshot are required"}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	settings := adapter.DefaultConfig()
	if err := engine.DecodeInstance(snapshot, ConfigKey, cfg.Instance, &settings); err != nil {
		return nil, err
	}

	return adapter.Open(ctx, settings, deps)
}
