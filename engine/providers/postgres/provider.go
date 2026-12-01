// Package postgres opens the adapter selected by a named configuration instance.
package postgres

import (
	"context"

	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/database/atomic"
	adapter "github.com/skolldire/go-engine/database/postgres"
	"github.com/skolldire/go-engine/engine"
)

// ConfigKey identifies the section containing named instances.
const ConfigKey = "sql"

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
func Open(ctx context.Context, snapshot *config.Snapshot, cfg Config, deps adapter.Dependencies) (*atomic.Pool, error) {
	if ctx == nil || snapshot == nil {
		return nil, &ConfigError{Field: "Input", Reason: "context and snapshot are required"}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	settings := struct {
		Backend        string `mapstructure:"backend"`
		adapter.Config `mapstructure:",squash"`
	}{Backend: "postgres", Config: adapter.DefaultConfig()}
	if err := engine.DecodeInstance(snapshot, ConfigKey, cfg.Instance, &settings); err != nil {
		return nil, err
	}
	if settings.Backend != "postgres" {
		return nil, &ConfigError{Field: "Backend", Reason: "does not match the selected SQL provider"}
	}
	return adapter.Open(ctx, settings.Config, deps)
}
