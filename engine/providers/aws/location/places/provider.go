// Package places opens a named Amazon Location Places client.
package places

import (
	"context"

	"github.com/skolldire/go-engine/aws/core"
	adapter "github.com/skolldire/go-engine/aws/location/places"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
)

// Config selects a profile under aws.location.places.instances.
type Config struct{ Instance string }

// ConfigError describes invalid provider configuration.
type ConfigError = engine.ConfigError

// DefaultConfig selects the default profile.
func DefaultConfig() Config { return Config{Instance: "default"} }

// Validate checks the profile selection.
func (c Config) Validate() error {
	if c.Instance == "" {
		return &ConfigError{Field: "instance", Reason: "is required"}
	}
	return nil
}

// Open validates the selected profile and constructs a Places client.
func Open(ctx context.Context, snapshot *config.Snapshot, session *core.Session, cfg Config, deps adapter.Dependencies) (*adapter.Client, error) {
	if ctx == nil || snapshot == nil {
		return nil, &ConfigError{Field: "input", Reason: "context and snapshot are required"}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	settings := adapter.DefaultConfig()
	if err := engine.DecodeInstance(snapshot, "aws.location.places", cfg.Instance, &settings); err != nil {
		return nil, err
	}
	return adapter.New(session, settings, deps)
}
