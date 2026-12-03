// Package redis opens an owned or borrowed go-redis client with explicit configuration.
package redis

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// ErrInvalidConfig is the error class for rejected configuration.
var ErrInvalidConfig = errors.New("invalid Redis configuration")

// ErrNilContext identifies an absent context.
var ErrNilContext = errors.New("nil context")

// ConfigError identifies an invalid field without echoing its value.
type ConfigError struct{ Field, Reason string }

func (e *ConfigError) Error() string { return "redis: " + e.Field + ": " + e.Reason }

// Unwrap identifies ConfigError as ErrInvalidConfig.
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// TLSConfig controls Redis transport verification.
type TLSConfig struct {
	Enabled    bool   `json:"enabled" mapstructure:"enabled"`
	ServerName string `json:"server_name" mapstructure:"server_name"`
	CAFile     string `json:"ca_file" mapstructure:"ca_file"`
}

// Config contains settings for a direct Redis client.
type Config struct {
	Host             string        `json:"host" mapstructure:"host"`
	Port             int           `json:"port" mapstructure:"port"`
	DB               int           `json:"db" mapstructure:"db"`
	Username         string        `json:"username" mapstructure:"username"`
	Password         string        `json:"password" mapstructure:"password"`
	PoolSize         int           `json:"pool_size" mapstructure:"pool_size"`
	DialTimeout      time.Duration `json:"dial_timeout" mapstructure:"dial_timeout"`
	ReadTimeout      time.Duration `json:"read_timeout" mapstructure:"read_timeout"`
	WriteTimeout     time.Duration `json:"write_timeout" mapstructure:"write_timeout"`
	OperationTimeout time.Duration `json:"operation_timeout" mapstructure:"operation_timeout"`
	ConnMaxLifetime  time.Duration `json:"conn_max_lifetime" mapstructure:"conn_max_lifetime"`
	TLS              TLSConfig     `json:"tls" mapstructure:"tls"`
}

// DefaultConfig returns a localhost configuration with TLS verification enabled.
func DefaultConfig() Config {
	return Config{
		Host: "localhost", Port: 6379, PoolSize: 10,
		DialTimeout: 5 * time.Second, ReadTimeout: 5 * time.Second,
		WriteTimeout: 5 * time.Second, OperationTimeout: 5 * time.Second,
		TLS: TLSConfig{Enabled: true},
	}
}

// Validate checks the literal configuration without connecting.
func (c Config) Validate() error {
	switch {
	case c.Host == "" || strings.ContainsAny(c.Host, " /\\@[]\t\r\n") ||
		(strings.Contains(c.Host, ":") && net.ParseIP(c.Host) == nil):
		return &ConfigError{"Host", "expected a hostname or bare IP address"}
	case c.Port < 1 || c.Port > 65535:
		return &ConfigError{"Port", "must be between 1 and 65535"}
	case c.DB < 0:
		return &ConfigError{"DB", "must be nonnegative"}
	case c.PoolSize < 1:
		return &ConfigError{"PoolSize", "must be positive"}
	case c.DialTimeout <= 0:
		return &ConfigError{"DialTimeout", "must be positive"}
	case c.ReadTimeout <= 0:
		return &ConfigError{"ReadTimeout", "must be positive"}
	case c.WriteTimeout <= 0:
		return &ConfigError{"WriteTimeout", "must be positive"}
	case c.OperationTimeout <= 0:
		return &ConfigError{"OperationTimeout", "must be positive"}
	case c.ConnMaxLifetime < 0:
		return &ConfigError{"ConnMaxLifetime", "must be nonnegative"}
	case !c.TLS.Enabled && (c.TLS.ServerName != "" || c.TLS.CAFile != ""):
		return &ConfigError{"TLS", "verification settings require TLS"}
	}
	return nil
}

// Dependencies contains an optional borrowed client or dynamic credentials.
type Dependencies struct {
	Client *redis.Client
	// CredentialsProvider is called by go-redis when authenticating a connection.
	// Leave the static username and password empty when using this callback.
	CredentialsProvider func(context.Context) (string, string, error)
}

// Client exposes Redis connectivity and the native command surface.
type Client struct {
	native           *redis.Client
	operationTimeout time.Duration
	owned            bool
}

// Open builds a client. Redis dials lazily. A borrowed client retains its configuration and ownership.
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
	if deps.CredentialsProvider != nil && (deps.Client != nil || cfg.Username != "" || cfg.Password != "") {
		return nil, &ConfigError{"CredentialsProvider", "conflicts with a borrowed client or static credentials"}
	}
	if deps.Client != nil {
		return &Client{native: deps.Client, operationTimeout: cfg.OperationTimeout}, nil
	}
	opt := &redis.Options{
		Addr: net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)), DB: cfg.DB,
		Username: cfg.Username, Password: cfg.Password, PoolSize: cfg.PoolSize,
		DialTimeout: cfg.DialTimeout, ReadTimeout: cfg.ReadTimeout, WriteTimeout: cfg.WriteTimeout,
		ContextTimeoutEnabled: true, MaxRetries: -1, DialerRetries: 1,
		ConnMaxLifetime: cfg.ConnMaxLifetime, CredentialsProviderContext: deps.CredentialsProvider,
	}
	if cfg.TLS.Enabled {
		tlsCfg := &tls.Config{ServerName: cfg.TLS.ServerName, MinVersion: tls.VersionTLS12}
		if cfg.TLS.CAFile != "" {
			pem, err := os.ReadFile(cfg.TLS.CAFile)
			if err != nil {
				return nil, &ConfigError{"TLS.CAFile", "cannot read certificate authority file"}
			}
			roots, err := x509.SystemCertPool()
			if err != nil {
				return nil, &ConfigError{"TLS.CAFile", "cannot load system certificate authorities"}
			}
			if !roots.AppendCertsFromPEM(pem) {
				return nil, &ConfigError{"TLS.CAFile", "expected a PEM certificate"}
			}
			tlsCfg.RootCAs = roots
		}
		opt.TLSConfig = tlsCfg
	}
	return &Client{native: redis.NewClient(opt), operationTimeout: cfg.OperationTimeout, owned: true}, nil
}

// Native returns the underlying SDK client. The wrapper retains its ownership.
func (c *Client) Native() *redis.Client { return c.native }

// Ping checks connectivity within the configured operation timeout.
func (c *Client) Ping(ctx context.Context) error {
	if ctx == nil {
		return ErrNilContext
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, c.operationTimeout)
	defer cancel()
	return c.native.Ping(ctx).Err()
}

// Close releases the owned client. A borrowed client stays open.
func (c *Client) Close() error {
	if c.owned {
		return c.native.Close()
	}
	return nil
}
