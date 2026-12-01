// Package gorm manages a GORM connection pool opened with an explicit dialector.
package gorm

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"reflect"
	"time"

	"github.com/skolldire/go-engine/database/atomic"
	native "gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

var (
	// ErrInvalidConfig identifies invalid construction settings.
	ErrInvalidConfig = errors.New("invalid GORM configuration")
	// ErrInvalidCall identifies invalid call arguments.
	ErrInvalidCall = errors.New("invalid GORM call")
	// ErrNilContext identifies a nil context.
	ErrNilContext = errors.New("nil context")
)

// ConfigError identifies a rejected setting without echoing its value.
type ConfigError struct{ Field, Reason string }

func (e *ConfigError) Error() string { return "gorm: " + e.Field + ": " + e.Reason }

// Unwrap identifies ConfigError as ErrInvalidConfig.
func (*ConfigError) Unwrap() error { return ErrInvalidConfig }

// Config contains pool settings, a table name prefix and a logging threshold.
type Config struct {
	Pool        atomic.Config `json:"pool" mapstructure:"pool"`
	TablePrefix string        `json:"table_prefix" mapstructure:"table_prefix"`
	LogLevel    string        `json:"log_level" mapstructure:"log_level"`
}

// DefaultConfig returns standard SQL pool settings and a warn logging threshold.
func DefaultConfig() Config { return Config{Pool: atomic.DefaultConfig(), LogLevel: "warn"} }

// Validate checks pool, naming and logging settings without I/O.
func (c Config) Validate() error {
	if err := c.Pool.Validate(); err != nil {
		return &ConfigError{"Pool", "invalid SQL pool configuration"}
	}
	for i, r := range c.TablePrefix {
		if r != '_' && (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (i == 0 || r < '0' || r > '9') {
			return &ConfigError{"TablePrefix", "expected a simple SQL identifier prefix"}
		}
	}
	switch c.LogLevel {
	case "silent", "error", "warn", "info":
		return nil
	default:
		return &ConfigError{"LogLevel", "expected silent, error, warn or info"}
	}
}

// Client owns the pool and exposes the native GORM query chain.
type Client struct {
	db               *native.DB
	pool             *sql.DB
	operationTimeout time.Duration
}

// Open initializes the dialector, applies pool settings and checks connectivity.
// Once dialector initialization starts, the dialector's pool is transferred to
// the client. Do not pass a shared pool or use it after a startup failure.
func Open(ctx context.Context, c Config, dialector native.Dialector) (*Client, error) {
	return OpenWithLogger(ctx, c, dialector, nil)
}

// OpenWithLogger is Open with a caller-owned slog logger.
func OpenWithLogger(ctx context.Context, c Config, dialector native.Dialector, log *slog.Logger) (*Client, error) {
	if ctx == nil {
		return nil, ErrNilContext
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if isNilDialector(dialector) {
		return nil, ErrInvalidCall
	}
	cfg := &native.Config{
		DisableAutomaticPing: true,
		Logger:               logger.Discard,
	}
	if c.TablePrefix != "" {
		cfg.NamingStrategy = schema.NamingStrategy{TablePrefix: c.TablePrefix}
	}
	if log != nil {
		cfg.Logger = slogAdapter{log: log, level: levels[c.LogLevel]}
	}
	probeCtx, cancel := context.WithTimeout(ctx, c.Pool.StartupTimeout)
	defer cancel()
	// Dialectors with their own setup queries can use this deadline as well.
	if bounded, ok := dialector.(interface{ SetStartupContext(context.Context) }); ok {
		bounded.SetStartupContext(probeCtx)
	}
	db, err := native.Open(dialector, cfg)
	if err != nil {
		return nil, err
	}
	pool, err := db.DB()
	if err != nil {
		return nil, err
	}
	pool.SetMaxOpenConns(c.Pool.MaxOpen)
	pool.SetMaxIdleConns(c.Pool.MaxIdle)
	pool.SetConnMaxLifetime(c.Pool.MaxLifetime)
	pool.SetConnMaxIdleTime(c.Pool.MaxIdleTime)

	if err := pool.PingContext(probeCtx); err != nil {
		return nil, errors.Join(err, pool.Close())
	}
	return &Client{db: db, pool: pool, operationTimeout: c.Pool.OperationTimeout}, nil
}

func isNilDialector(dialector native.Dialector) bool {
	if dialector == nil {
		return true
	}
	v := reflect.ValueOf(dialector)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return v.IsNil()
	default:
		return false
	}
}

// DB returns the native GORM handle. The client retains ownership of the pool.
func (c *Client) DB() *native.DB { return c.db }

// WithContext starts a native query chain using the caller's context.
func (c *Client) WithContext(ctx context.Context) *native.DB {
	if ctx == nil {
		db := c.db.Session(&native.Session{})
		_ = db.AddError(ErrNilContext)
		return db
	}
	return c.db.WithContext(ctx)
}

// Ping checks pool health within the configured operation timeout.
func (c *Client) Ping(ctx context.Context) error {
	if ctx == nil {
		return ErrNilContext
	}
	ctx, cancel := context.WithTimeout(ctx, c.operationTimeout)
	defer cancel()
	return c.pool.PingContext(ctx)
}

// Transaction uses GORM transaction semantics within the configured operation timeout.
func (c *Client) Transaction(ctx context.Context, fn func(*native.DB) error) error {
	if ctx == nil {
		return ErrNilContext
	}
	if fn == nil {
		return ErrInvalidCall
	}
	ctx, cancel := context.WithTimeout(ctx, c.operationTimeout)
	defer cancel()
	return c.db.WithContext(ctx).Transaction(fn)
}

// Migrate explicitly applies GORM schema migrations for the given models.
func (c *Client) Migrate(ctx context.Context, models ...any) error {
	if ctx == nil {
		return ErrNilContext
	}
	ctx, cancel := context.WithTimeout(ctx, c.operationTimeout)
	defer cancel()
	return c.db.WithContext(ctx).AutoMigrate(models...)
}

// Close releases the owned SQL pool.
func (c *Client) Close() error { return c.pool.Close() }
