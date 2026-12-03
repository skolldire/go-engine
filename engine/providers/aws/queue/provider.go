// Package queue opens an AWS queue instance selected from a configuration snapshot.
package queue

import (
	"context"
	"fmt"

	"github.com/skolldire/go-engine/aws/core"
	awsqueue "github.com/skolldire/go-engine/aws/queue"
	"github.com/skolldire/go-engine/concurrency"
	"github.com/skolldire/go-engine/config"
)

// Config selects a configured instance and caps its concurrent handlers.
type Config struct {
	Instance string
	Workers  int
}

// DefaultConfig allows one worker.
func DefaultConfig() Config { return Config{Workers: 1} }

// Validate checks the alias and concurrency limit.
func (cfg Config) Validate() error {
	if cfg.Instance == "" {
		return &awsqueue.ConfigError{Field: "Instance", Reason: "is required"}
	}
	if cfg.Workers <= 0 || cfg.Workers > 64 {
		return &awsqueue.ConfigError{Field: "Workers", Reason: "must be between 1 and 64"}
	}
	return nil
}

// Open decodes aws.queue.instances and builds an explicitly named queue client.
func Open(ctx context.Context, snapshot *config.Snapshot, session *core.Session, cfg Config, deps awsqueue.Dependencies) (*awsqueue.Client, error) {
	if ctx == nil || snapshot == nil {
		return nil, &awsqueue.ConfigError{Field: "Source", Reason: "context and snapshot are required"}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	var section struct {
		Instances map[string]awsqueue.Config `mapstructure:"instances"`
	}
	if err := snapshot.Decode("aws.queue", &section); err != nil {
		return nil, err
	}
	settings, ok := section.Instances[cfg.Instance]
	if !ok {
		return nil, fmt.Errorf("aws.queue.instances: instance %q: %w", cfg.Instance, config.ErrSectionMissing)
	}
	if deps.Admission == nil {
		limiter, err := concurrency.NewLimiter(concurrency.LimiterConfig{Capacity: int64(cfg.Workers)})
		if err != nil {
			return nil, err
		}
		deps.Admission = limiter
	}
	return awsqueue.New(session, settings, deps)
}
