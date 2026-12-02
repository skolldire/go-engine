// Package elasticache opens a named ElastiCache IAM-authenticated Redis client.
package elasticache

import (
	"context"
	"time"

	"github.com/skolldire/go-engine/aws/core"
	signer "github.com/skolldire/go-engine/aws/elasticache"
	"github.com/skolldire/go-engine/config"
	redis "github.com/skolldire/go-engine/database/redis/native"
	"github.com/skolldire/go-engine/engine"
)

// Config selects a named instance under redis.instances.
type Config struct{ Instance string }

// ConfigError describes an invalid builder setting.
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

// Open opens a lazy Redis client with verified TLS and IAM credentials.
func Open(ctx context.Context, snapshot *config.Snapshot, session *core.Session, cfg Config) (*redis.Client, error) {
	if ctx == nil {
		return nil, &ConfigError{Field: "context", Reason: "is required"}
	}
	settings, deps, err := prepare(snapshot, session, cfg)
	if err != nil {
		return nil, err
	}
	return redis.Open(ctx, settings, deps)
}

func prepare(snapshot *config.Snapshot, session *core.Session, cfg Config) (redis.Config, redis.Dependencies, error) {
	var deps redis.Dependencies
	if snapshot == nil {
		return redis.Config{}, deps, &ConfigError{Field: "snapshot", Reason: "is required"}
	}
	if err := cfg.Validate(); err != nil {
		return redis.Config{}, deps, err
	}
	selected := struct {
		redis.Config `mapstructure:",squash"`
		CacheName    string `mapstructure:"cache_name"`
	}{Config: redis.DefaultConfig()}
	selected.ConnMaxLifetime = 11 * time.Hour
	if err := engine.DecodeInstance(snapshot, "redis", cfg.Instance, &selected); err != nil {
		return redis.Config{}, deps, err
	}
	if !selected.TLS.Enabled {
		return redis.Config{}, deps, &ConfigError{Field: "tls", Reason: "ElastiCache IAM requires TLS"}
	}
	if selected.Password != "" {
		return redis.Config{}, deps, &ConfigError{Field: "password", Reason: "selected instance uses IAM credentials"}
	}
	if selected.ConnMaxLifetime <= 0 || selected.ConnMaxLifetime >= 12*time.Hour {
		return redis.Config{}, deps, &ConfigError{Field: "conn_max_lifetime", Reason: "must be positive and shorter than the 12-hour IAM session"}
	}
	username := selected.Username
	token, err := signer.New(session, signer.Config{CacheName: selected.CacheName, Username: username})
	if err != nil {
		return redis.Config{}, deps, err
	}
	deps.CredentialsProvider = func(ctx context.Context) (string, string, error) {
		secret, err := token.Token(ctx)
		return username, secret, err
	}
	selected.Username = ""
	return selected.Config, deps, nil
}
