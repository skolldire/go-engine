// Package s3vectors opens a named Amazon S3 vector index.
package s3vectors

import (
	"context"

	"github.com/skolldire/go-engine/aws/core"
	adapter "github.com/skolldire/go-engine/aws/s3vectors"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
)

// Config selects a profile under aws.s3vectors.instances.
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
func Open[M any](ctx context.Context, snapshot *config.Snapshot, session *core.Session, cfg Config, deps adapter.Dependencies) (*adapter.Client[M], error) {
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
	if err := engine.DecodeInstance(snapshot, "aws.s3vectors", cfg.Instance, &settings); err != nil {
		return nil, err
	}
	return adapter.New[M](session, settings, deps)
}
