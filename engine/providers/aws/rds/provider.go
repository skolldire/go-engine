// Package rds opens a named PostgreSQL pool that authenticates with RDS IAM.
package rds

import (
	"context"

	"github.com/skolldire/go-engine/aws/core"
	signer "github.com/skolldire/go-engine/aws/rds"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/database/atomic"
	"github.com/skolldire/go-engine/database/postgres"
	"github.com/skolldire/go-engine/engine"
)

// Config selects a PostgreSQL instance under sql.instances.
type Config struct{ Instance string }

// ConfigError describes invalid provider configuration.
type ConfigError = engine.ConfigError

// DefaultConfig selects the default instance.
func DefaultConfig() Config { return Config{Instance: "default"} }

// Validate checks the instance selection.
func (c Config) Validate() error {
	if c.Instance == "" {
		return &ConfigError{Field: "instance", Reason: "is required"}
	}
	return nil
}

// Open opens a PostgreSQL pool with a freshly signed IAM token at each physical connection.
func Open(ctx context.Context, snapshot *config.Snapshot, session *core.Session, cfg Config, deps postgres.Dependencies) (*atomic.Pool, error) {
	if ctx == nil {
		return nil, &ConfigError{Field: "context", Reason: "is required"}
	}
	settings, deps, err := prepare(snapshot, session, cfg, deps)
	if err != nil {
		return nil, err
	}
	return postgres.Open(ctx, settings, deps)
}

func prepare(snapshot *config.Snapshot, session *core.Session, cfg Config, deps postgres.Dependencies) (postgres.Config, postgres.Dependencies, error) {
	if snapshot == nil {
		return postgres.Config{}, deps, &ConfigError{Field: "snapshot", Reason: "is required"}
	}
	if err := cfg.Validate(); err != nil {
		return postgres.Config{}, deps, err
	}
	selected := struct {
		Backend         string `mapstructure:"backend"`
		postgres.Config `mapstructure:",squash"`
	}{Backend: "postgres", Config: postgres.DefaultConfig()}
	if err := engine.DecodeInstance(snapshot, "sql", cfg.Instance, &selected); err != nil {
		return postgres.Config{}, deps, err
	}
	if selected.Backend != "postgres" {
		return postgres.Config{}, deps, &ConfigError{Field: "backend", Reason: "the RDS provider requires PostgreSQL"}
	}
	if selected.TLSMode != "verify-full" {
		return postgres.Config{}, deps, &ConfigError{Field: "tls_mode", Reason: "the RDS provider requires verify-full TLS"}
	}
	if selected.Password != "" || deps.PasswordProvider != nil {
		return postgres.Config{}, deps, &ConfigError{Field: "password", Reason: "the RDS provider supplies the database credentials"}
	}
	token, err := signer.New(session, signer.Config{Host: selected.Host, Port: selected.Port, Username: selected.Username})
	if err != nil {
		return postgres.Config{}, deps, err
	}
	deps.PasswordProvider = token.Token
	return selected.Config, deps, nil
}
