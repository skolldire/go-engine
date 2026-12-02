// Package events opens a named AppSync Event API publisher.
package events

import (
	"context"

	adapter "github.com/skolldire/go-engine/aws/appsync/events"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
)

// Config selects a profile under aws.appsync.events.instances.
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

// Open validates the selected profile and constructs a typed client.
func Open[T any](ctx context.Context, snapshot *config.Snapshot, session *core.Session, cfg Config, deps adapter.Dependencies) (*adapter.Client[T], error) {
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
	if err := engine.DecodeInstance(snapshot, "aws.appsync.events", cfg.Instance, &settings); err != nil {
		return nil, err
	}
	return adapter.New[T](session, settings, deps)
}
