// Package comprehend opens a named AWS Comprehend instance.
package comprehend

import (
	"context"

	adapter "github.com/skolldire/go-engine/aws/comprehend"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
)

// Config selects an instance from aws.comprehend.instances.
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
func Open(ctx context.Context, snapshot *config.Snapshot, session *core.Session, cfg Config) (*adapter.Client, error) {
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
	if err := engine.DecodeInstance(snapshot, "aws.comprehend", cfg.Instance, &settings); err != nil {
		return nil, err
	}
	return adapter.New(session, settings)
}
