// Package memcached opens an owned or borrowed Memcached client.
package memcached

import (
	"context"
	"errors"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/bradfitz/gomemcache/memcache"
)

// ErrInvalidConfig is the error class for rejected configuration.
var ErrInvalidConfig = errors.New("invalid Memcached configuration")

// ErrNilContext identifies an absent context.
var ErrNilContext = errors.New("nil context")

// ConfigError identifies an invalid field without echoing its value.
type ConfigError struct{ Field, Reason string }

func (e *ConfigError) Error() string { return "memcached: " + e.Field + ": " + e.Reason }

// Unwrap identifies ConfigError as ErrInvalidConfig.
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// Config sets server selection and native I/O limits.
type Config struct {
	Servers      []string      `json:"servers" mapstructure:"servers"`
	Timeout      time.Duration `json:"timeout" mapstructure:"timeout"`
	MaxIdleConns int           `json:"max_idle_conns" mapstructure:"max_idle_conns"`
}

// DefaultConfig returns local single-server defaults.
func DefaultConfig() Config {
	return Config{Servers: []string{"127.0.0.1:11211"}, Timeout: 5 * time.Second, MaxIdleConns: 2}
}

// Validate checks the literal configuration without resolving DNS.
func (c Config) Validate() error {
	switch {
	case len(c.Servers) == 0:
		return &ConfigError{"Servers", "must include at least one server"}
	case c.Timeout <= 0:
		return &ConfigError{"Timeout", "must be positive"}
	case c.MaxIdleConns <= 0:
		return &ConfigError{"MaxIdleConns", "must be positive"}
	}
	for _, server := range c.Servers {
		host, service, err := net.SplitHostPort(server)
		port, portErr := strconv.Atoi(service)
		if err != nil || portErr != nil || port < 1 || port > 65535 || host == "" || strings.ContainsAny(host, " /\\@\t\r\n") {
			return &ConfigError{"Servers", "expected host:port with numeric port between 1 and 65535"}
		}
	}
	return nil
}

// Dependencies contains an optional caller-owned client.
type Dependencies struct{ Client *memcache.Client }

// Client exposes Memcached connectivity and native commands.
type Client struct {
	native *memcache.Client
	owned  bool
}

// Open resolves server addresses. Network connections are made by the SDK on demand.
// A borrowed client retains its configuration and ownership.
func Open(ctx context.Context, cfg Config, deps Dependencies) (*Client, error) {
	if ctx == nil {
		return nil, ErrNilContext
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if deps.Client != nil {
		return &Client{native: deps.Client}, nil
	}
	servers := new(memcache.ServerList)
	if err := servers.SetServers(cfg.Servers...); err != nil {
		return nil, &ConfigError{"Servers", "cannot resolve server address"}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	client := memcache.NewFromSelector(servers)
	client.Timeout = cfg.Timeout
	client.MaxIdleConns = cfg.MaxIdleConns
	return &Client{native: client, owned: true}, nil
}

// Native returns the underlying SDK client. The wrapper retains its ownership.
func (c *Client) Native() *memcache.Client { return c.native }

// Ping checks each server using the SDK timeout. Context cancellation is checked
// before and after the synchronous call because the SDK has no context-aware Ping.
func (c *Client) Ping(ctx context.Context) error {
	if ctx == nil {
		return ErrNilContext
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	err := c.native.Ping()
	if ctx.Err() != nil {
		return errors.Join(ctx.Err(), err)
	}
	return err
}

// Close drops the owned client's idle connections. Stop active work first.
// A borrowed client stays open.
func (c *Client) Close() error {
	if c.owned {
		return c.native.Close()
	}
	return nil
}
