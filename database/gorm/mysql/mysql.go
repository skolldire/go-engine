// Package mysql constructs a GORM MySQL or MariaDB dialector over an explicit pool.
package mysql

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// ErrInvalidConfig identifies rejected dialector settings.
var ErrInvalidConfig = errors.New("invalid GORM MySQL or MariaDB configuration")

// ConfigError identifies a rejected field without echoing its value.
type ConfigError struct{ Field, Reason string }

func (e *ConfigError) Error() string { return "gorm mysql: " + e.Field + ": " + e.Reason }

// Unwrap identifies the local invalid-configuration sentinel.
func (*ConfigError) Unwrap() error { return ErrInvalidConfig }

// Config limits native setup and configures the dialector.
type Config struct {
	StartupTimeout time.Duration `json:"startup_timeout" mapstructure:"startup_timeout"`

	DisableReturning bool `json:"disable_returning" mapstructure:"disable_returning"`
}

// DefaultConfig supplies a five-second startup timeout.
func DefaultConfig() Config { return Config{StartupTimeout: 5 * time.Second} }

// Validate checks literal settings without I/O.
func (c Config) Validate() error {
	if c.StartupTimeout <= 0 {
		return &ConfigError{"StartupTimeout", "must be positive"}
	}
	return nil
}

// New constructs a MySQL or MariaDB dialector without opening a connection.
// A dialector is for a single GORM initialization.
func New(db *sql.DB, cfg Config) (gorm.Dialector, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if db == nil {
		return nil, &ConfigError{"Pool", "must be non-nil"}
	}
	native := &mysql.Dialector{Config: &mysql.Config{Conn: db, DisableWithReturning: cfg.DisableReturning}}
	return &dialector{Dialector: native, pool: db, timeout: cfg.StartupTimeout}, nil
}

type dialector struct {
	*mysql.Dialector
	pool    *sql.DB
	timeout time.Duration
	startup context.Context
}

// SetStartupContext supplies the caller's startup budget for GORM initialization.
func (d *dialector) SetStartupContext(ctx context.Context) { d.startup = ctx }

func (d *dialector) Initialize(db *gorm.DB) error {
	parent := d.startup
	d.startup = nil
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, d.timeout)
	defer cancel()
	// The official dialect uses Background for its version probe.
	d.Conn = initializationPool{DB: d.pool, ctx: ctx}
	defer func() {
		d.Conn = d.pool
		db.ConnPool = d.pool
	}()
	return d.Dialector.Initialize(db)
}

type initializationPool struct {
	*sql.DB
	ctx context.Context
}

func (p initializationPool) QueryRowContext(_ context.Context, query string, args ...any) *sql.Row {
	return p.DB.QueryRowContext(p.ctx, query, args...)
}
