// Package secrets reads secure parameters by name from Parameter Store.
package secrets

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
	"github.com/skolldire/go-engine/aws/core"
)

// Config controls the value cache. A zero TTL disables caching.
type Config struct {
	TTL        time.Duration `json:"ttl" mapstructure:"ttl"`
	MaxEntries int           `json:"max_entries" mapstructure:"max_entries"`
}

// ConfigError describes rejected input.
type ConfigError = core.ConfigError

// DefaultConfig caches up to 128 secrets for one minute.
func DefaultConfig() Config { return Config{TTL: time.Minute, MaxEntries: 128} }

// Validate checks the cache settings.
func (c Config) Validate() error {
	if c.TTL < 0 {
		return &ConfigError{Field: "TTL", Reason: "must be nonnegative"}
	}
	if c.MaxEntries < 0 || c.TTL > 0 && c.MaxEntries == 0 {
		return &ConfigError{Field: "MaxEntries", Reason: "must be positive when caching"}
	}
	return nil
}

// Secrets is the application secret lookup port.
type Secrets interface {
	Get(context.Context, string) (string, error)
}

// Dependencies contains optional operation middleware.
type Dependencies struct{ Wrap core.Middleware }

type cached struct {
	value   string
	expires time.Time
}

// Client reads and caches parameters.
type Client struct {
	session *core.Session
	native  *ssm.Client
	cfg     Config
	wrap    core.Middleware
	mu      sync.Mutex
	cache   map[string]cached
}

// New constructs a client without making a request.
func New(session *core.Session, cfg Config, deps Dependencies) (*Client, error) {
	if session == nil || session.Timeout() <= 0 {
		return nil, &ConfigError{Field: "Session", Reason: "a loaded session is required"}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Client{session: session, native: ssm.NewFromConfig(session.Raw()), cfg: cfg, wrap: deps.Wrap, cache: make(map[string]cached)}, nil
}

// Raw returns the native client.
func (c *Client) Raw() *ssm.Client { return c.native }

// Get returns a decrypted parameter by name.
func (c *Client) Get(ctx context.Context, name string) (string, error) {
	if ctx == nil || name == "" || len(name) > 2048 {
		return "", &ConfigError{Field: "Name", Reason: "context and a parameter name are required"}
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	c.mu.Lock()
	item := c.cache[name]
	c.mu.Unlock()
	if time.Now().Before(item.expires) {
		return item.value, nil
	}
	value, err := core.CallRead(ctx, c.session, c.wrap, "get parameter", name, func(ctx context.Context) (string, error) {
		out, err := c.native.GetParameter(ctx, &ssm.GetParameterInput{Name: aws.String(name), WithDecryption: aws.Bool(true)})
		if err != nil {
			return "", err
		}
		if out.Parameter == nil {
			return "", core.ErrNotFound
		}
		return aws.ToString(out.Parameter.Value), nil
	})
	if err == nil && c.cfg.TTL > 0 {
		c.mu.Lock()
		if len(c.cache) >= c.cfg.MaxEntries {
			clear(c.cache)
		}
		c.cache[name] = cached{value, time.Now().Add(c.cfg.TTL)}
		c.mu.Unlock()
	}
	return value, err
}

// GetJSON reads and decodes a parameter through the port.
func GetJSON[T any](ctx context.Context, port Secrets, name string) (T, error) {
	var value T
	text, err := port.Get(ctx, name)
	if err != nil {
		return value, err
	}
	if err = json.Unmarshal([]byte(text), &value); err != nil {
		return value, errors.Join(core.ErrInvalidInput, err)
	}
	return value, nil
}
