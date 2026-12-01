// Package appconfig opens a named AWS appconfig instance.
package appconfig

import (
	"context"

	adapter "github.com/skolldire/go-engine/aws/appconfig"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
)

// Config selects an instance from aws.appconfig.instances.
type Config struct{ Instance string }

// ConfigError describes rejected provider configuration.
type ConfigError = engine.ConfigError

// DefaultConfig selects the default instance.
func DefaultConfig() Config { return Config{Instance: "default"} }

// Validate checks the selected instance.
func (c Config) Validate() error {
	if c.Instance == "" {
		return &ConfigError{Field: "Instance", Reason: "is required"}
	}
	return nil
}

// Open reads the instance into adapter defaults and constructs the client.
func Open[T any](ctx context.Context, snapshot *config.Snapshot, session *core.Session, cfg Config, deps adapter.Dependencies[T]) (*adapter.Client[T], error) {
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
	if err := engine.DecodeInstance(snapshot, "aws.appconfig", cfg.Instance, &settings); err != nil {
		return nil, err
	}
	return adapter.Open(ctx, session, settings, deps)
}
