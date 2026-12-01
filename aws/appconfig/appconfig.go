// Package appconfig loads and refreshes validated, typed JSON from AWS AppConfig.
package appconfig

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/appconfigdata"
	"github.com/skolldire/go-engine/aws/core"
)

var (
	// ErrInvalidPayload means the fetched configuration failed decoding or validation.
	ErrInvalidPayload = errors.New("aws/appconfig: configuration failed JSON decoding or validation")
	// ErrAlreadyRunning means another goroutine already owns the polling session.
	ErrAlreadyRunning = errors.New("aws/appconfig: polling already running")
)

// ConfigError describes rejected client settings.
type ConfigError = core.ConfigError

// Config selects a deployed configuration by name or ID.
type Config struct {
	Application    string `mapstructure:"application"`
	Environment    string `mapstructure:"environment"`
	Profile        string `mapstructure:"profile"`
	MinPollSeconds int32  `mapstructure:"min_poll_seconds"`
}

// DefaultConfig sets the minimum supported polling interval.
func DefaultConfig() Config { return Config{MinPollSeconds: 15} }

// Dependencies supplies application-specific validation. The validator is called
// at startup and on refresh. It must treat the decoded value as read-only.
type Dependencies[T any] struct{ Validate func(T) error }

// Client holds the last accepted configuration and owns a single polling session.
type Client[T any] struct {
	session  *core.Session
	native   *appconfigdata.Client
	cfg      Config
	validate func(T) error
	running  atomic.Bool

	mu        sync.RWMutex
	payload   []byte
	lastError error

	// The poller owns these fields after Open returns.
	token    *string
	interval time.Duration
	nextPoll time.Time
}

// Validate checks the configuration identifiers and polling interval.
func (cfg Config) Validate() error {
	for _, field := range []struct{ name, value string }{
		{"application", cfg.Application}, {"environment", cfg.Environment}, {"profile", cfg.Profile},
	} {
		if strings.TrimSpace(field.value) == "" {
			return &ConfigError{Field: field.name, Reason: "is required"}
		}
	}
	if cfg.MinPollSeconds != 0 && (cfg.MinPollSeconds < 15 || cfg.MinPollSeconds > 86400) {
		return &ConfigError{Field: "min_poll_seconds", Reason: "must be between 15 and 86400"}
	}
	return nil
}

// Open fetches and validates the initial configuration before returning.
func Open[T any](ctx context.Context, session *core.Session, cfg Config, deps Dependencies[T]) (*Client[T], error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if cfg.MinPollSeconds == 0 {
		cfg.MinPollSeconds = DefaultConfig().MinPollSeconds
	}
	if ctx == nil {
		return nil, &ConfigError{Field: "context", Reason: "is required"}
	}
	if session == nil {
		return nil, &ConfigError{Field: "session", Reason: "is required"}
	}
	if deps.Validate == nil {
		return nil, &ConfigError{Field: "validate", Reason: "is required"}
	}
	client := &Client[T]{
		session: session, cfg: cfg, native: appconfigdata.NewFromConfig(session.Raw()), validate: deps.Validate,
		interval: time.Duration(cfg.MinPollSeconds) * time.Second,
	}
	if err := client.poll(ctx); err != nil {
		return nil, err
	}
	if client.payload == nil {
		return nil, ErrInvalidPayload
	}
	return client, nil
}

// Raw returns the native AppConfig Data client for advanced use.
func (c *Client[T]) Raw() *appconfigdata.Client { return c.native }

// Current decodes a fresh copy of the latest accepted configuration.
func (c *Client[T]) Current() (T, error) {
	c.mu.RLock()
	payload := c.payload
	c.mu.RUnlock()
	var value T
	if err := json.Unmarshal(payload, &value); err != nil {
		return value, ErrInvalidPayload
	}
	return value, nil
}

// LastError reports the latest refresh failure. A valid replacement clears it.
func (c *Client[T]) LastError() error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.lastError
}

// Run refreshes the configuration until ctx is canceled. A failed refresh
// preserves the current snapshot. Run returns nil on cancellation.
func (c *Client[T]) Run(ctx context.Context) error {
	if !c.running.CompareAndSwap(false, true) {
		return ErrAlreadyRunning
	}
	defer c.running.Store(false)
	for ctx.Err() == nil {
		timer := time.NewTimer(time.Until(c.nextPoll))
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil
		case <-timer.C:
		}
		if err := c.poll(ctx); err != nil && ctx.Err() == nil {
			c.mu.Lock()
			c.lastError = err
			c.mu.Unlock()
		}
	}
	return nil
}

func (c *Client[T]) poll(ctx context.Context) error {
	defer func() { c.nextPoll = time.Now().Add(c.interval) }()
	if c.token == nil {
		session, err := core.Call(ctx, c.session, nil, "start configuration session", c.cfg.Profile, func(ctx context.Context) (*appconfigdata.StartConfigurationSessionOutput, error) {
			return c.native.StartConfigurationSession(ctx, &appconfigdata.StartConfigurationSessionInput{
				ApplicationIdentifier: aws.String(c.cfg.Application), EnvironmentIdentifier: aws.String(c.cfg.Environment),
				ConfigurationProfileIdentifier: aws.String(c.cfg.Profile), RequiredMinimumPollIntervalInSeconds: aws.Int32(c.cfg.MinPollSeconds),
			})
		})
		if err != nil {
			return err
		}
		c.token = session.InitialConfigurationToken
	}
	// A token is single-use even when the outcome of sending it is unknown.
	latest, err := core.Call(ctx, c.session, nil, "get latest configuration", c.cfg.Profile, func(ctx context.Context) (*appconfigdata.GetLatestConfigurationOutput, error) {
		return c.native.GetLatestConfiguration(ctx, &appconfigdata.GetLatestConfigurationInput{
			ConfigurationToken: c.token,
		}, func(options *appconfigdata.Options) { options.Retryer = aws.NopRetryer{} })
	})
	if err != nil {
		c.token = nil
		return err
	}
	c.token = latest.NextPollConfigurationToken
	c.interval = max(time.Duration(latest.NextPollIntervalInSeconds), time.Duration(c.cfg.MinPollSeconds)) * time.Second
	if len(latest.Configuration) == 0 {
		return nil
	}
	return c.update(latest.Configuration)
}

func (c *Client[T]) update(payload []byte) error {
	if _, err := decode(payload, c.validate); err != nil {
		return err
	}
	c.mu.Lock()
	c.payload = bytes.Clone(payload)
	c.lastError = nil
	c.mu.Unlock()
	return nil
}

func decode[T any](payload []byte, validate func(T) error) (T, error) {
	var value T
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.DisallowUnknownFields()
	if bytes.Equal(bytes.TrimSpace(payload), []byte("null")) ||
		decoder.Decode(&value) != nil || decoder.Decode(new(any)) != io.EOF || validate(value) != nil {
		return value, ErrInvalidPayload
	}
	return value, nil
}
