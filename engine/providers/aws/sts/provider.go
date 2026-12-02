// Package sts opens an AWS session from a named IAM role profile.
package sts

import (
	"context"

	"github.com/skolldire/go-engine/aws/core"
	roles "github.com/skolldire/go-engine/aws/sts"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
)

// Config selects a profile under aws.sts.instances.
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

// Open validates the selected profile and derives a session from source.
func Open(ctx context.Context, snapshot *config.Snapshot, source *core.Session, cfg Config) (*core.Session, error) {
	if snapshot == nil {
		return nil, &ConfigError{Field: "snapshot", Reason: "is required"}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	role := roles.DefaultConfig()
	if err := engine.DecodeInstance(snapshot, "aws.sts", cfg.Instance, &role); err != nil {
		return nil, err
	}
	return roles.AssumeRole(ctx, source, role)
}
