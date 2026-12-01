// Package mongodb opens an owned or borrowed MongoDB client.
package mongodb

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// ErrInvalidConfig is the error class for rejected configuration.
var ErrInvalidConfig = errors.New("invalid MongoDB configuration")

// ErrNilContext identifies an absent context.
var ErrNilContext = errors.New("nil context")

// ConfigError identifies an invalid field without echoing its value.
type ConfigError struct{ Field, Reason string }

func (e *ConfigError) Error() string { return "mongodb: " + e.Field + ": " + e.Reason }

// Unwrap identifies ConfigError as ErrInvalidConfig.
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// Config sets the connection and database selector.
type Config struct {
	URI              string        `json:"uri" mapstructure:"uri"`
	Database         string        `json:"database" mapstructure:"database"`
	MaxPoolSize      uint64        `json:"max_pool_size" mapstructure:"max_pool_size"`
	MinPoolSize      uint64        `json:"min_pool_size" mapstructure:"min_pool_size"`
	ConnectTimeout   time.Duration `json:"connect_timeout" mapstructure:"connect_timeout"`
	OperationTimeout time.Duration `json:"operation_timeout" mapstructure:"operation_timeout"`
}

// DefaultConfig supplies pool and timeout defaults. Set URI and Database before Open.
func DefaultConfig() Config {
	return Config{MaxPoolSize: 100, ConnectTimeout: 5 * time.Second, OperationTimeout: 10 * time.Second}
}

// Validate checks the literal configuration without resolving DNS.
func (c Config) Validate() error {
	scheme, address, hasScheme := strings.Cut(c.URI, "://")
	switch {
	case !hasScheme || (scheme != "mongodb" && scheme != "mongodb+srv") || address == "":
		return &ConfigError{"URI", "expected a MongoDB connection string"}
	case c.Database == "" || strings.ContainsAny(c.Database, "/\\. \"$*<>:|?\x00"):
		return &ConfigError{"Database", "expected a valid database name"}
	case c.MaxPoolSize == 0 || c.MinPoolSize > c.MaxPoolSize:
		return &ConfigError{"MaxPoolSize", "must be positive and at least MinPoolSize"}
	case c.ConnectTimeout <= 0:
		return &ConfigError{"ConnectTimeout", "must be positive"}
	case c.OperationTimeout <= 0:
		return &ConfigError{"OperationTimeout", "must be positive"}
	}
	return nil
}

// Dependencies contains an optional caller-owned client.
type Dependencies struct{ Client *mongo.Client }

// Client exposes MongoDB connectivity and native database handles.
type Client struct {
	native           *mongo.Client
	database         *mongo.Database
	operationTimeout time.Duration
	owned            bool
}

// Open starts an owned client's monitoring. Call Ping to verify server availability.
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
	client := deps.Client
	owned := client == nil
	if owned {
		opts := options.Client().ApplyURI(cfg.URI).
			SetMaxPoolSize(cfg.MaxPoolSize).SetMinPoolSize(cfg.MinPoolSize).
			SetConnectTimeout(cfg.ConnectTimeout).SetServerSelectionTimeout(cfg.OperationTimeout).
			SetTimeout(cfg.OperationTimeout).SetRetryReads(false).SetRetryWrites(false)
		if err := opts.Validate(); err != nil {
			return nil, &ConfigError{"URI", "invalid MongoDB URI or incompatible options"}
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		var err error
		client, err = mongo.Connect(ctx, opts)
		if err != nil {
			return nil, err
		}
	}
	return &Client{
		native: client, database: client.Database(cfg.Database),
		operationTimeout: cfg.OperationTimeout, owned: owned,
	}, nil
}

// Native returns the underlying SDK client. The wrapper retains its ownership.
func (c *Client) Native() *mongo.Client { return c.native }

// Database returns the native handle for the configured database.
func (c *Client) Database() *mongo.Database { return c.database }

// Collection returns the native handle for a collection in the configured database.
func (c *Client) Collection(name string) *mongo.Collection { return c.database.Collection(name) }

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
	return c.native.Ping(ctx, nil)
}

// Disconnect releases the owned client. A borrowed client stays open.
func (c *Client) Disconnect(ctx context.Context) error {
	if ctx == nil {
		return ErrNilContext
	}
	if c.owned {
		return c.native.Disconnect(ctx)
	}
	return nil
}
