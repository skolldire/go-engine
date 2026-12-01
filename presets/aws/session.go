// Package aws loads the AWS session shared by an application's service providers.
package aws

import (
	"context"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/config"
)

// Config selects the settings section for the shared AWS session.
type Config struct {
	Section string
}

// ConfigError reports rejected settings.
type ConfigError = config.ConfigError

// DefaultConfig uses aws.session.
func DefaultConfig() Config { return Config{Section: "aws.session"} }

// Validate requires a settings section.
func (c Config) Validate() error {
	if c.Section == "" {
		return &ConfigError{Field: "Section", Reason: "is required"}
	}
	return nil
}

// Load builds one shared session from the snapshot and standard credential chain.
func Load(ctx context.Context, snapshot *config.Snapshot, cfg Config) (*core.Session, error) {
	if snapshot == nil {
		return nil, &ConfigError{Field: "Snapshot", Reason: "is required"}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	settings := core.DefaultConfig()
	if err := snapshot.Decode(cfg.Section, &settings); err != nil {
		return nil, err
	}
	return core.Load(ctx, settings)
}
