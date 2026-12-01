package sqlite

import (
	"context"
	"database/sql/driver"
	"errors"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"

	atomic "github.com/skolldire/go-engine/database/atomic"
	native "modernc.org/sqlite"
)

// ErrInvalidConfig identifies invalid SQLite configuration.
var ErrInvalidConfig = errors.New("invalid sqlite configuration")

// ConfigError identifies a field without printing its value.
type ConfigError struct {
	// Field identifies the invalid field without its supplied value.
	Field string
	// Reason describes the validation failure without secrets.
	Reason string
}

// Error returns the local validation message.
func (e *ConfigError) Error() string { return "sqlite " + e.Field + ": " + e.Reason }

// Unwrap exposes ErrInvalidConfig.
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// Config sets literal path and per-connection SQLite policy.
type Config struct {
	// Path sets the explicit path; see DefaultConfig, Validate and README.md.
	Path string `mapstructure:"path" json:"path"`
	// ReadOnly opens an existing file for reads only.
	ReadOnly bool `mapstructure:"read_only" json:"read_only"`
	// TxLock selects immediate, deferred or exclusive native transaction admission.
	TxLock string `mapstructure:"tx_lock" json:"tx_lock"`
	// BusyTimeout sets the per-connection lock wait in whole milliseconds, up to 2,147,483,647.
	BusyTimeout time.Duration `mapstructure:"busy_timeout" json:"busy_timeout"`
	// Pool sets explicit atomic pool and transaction budgets.
	Pool atomic.Config `mapstructure:"pool" json:"pool"`
}

// DefaultConfig uses a single writable connection and immediate transactions.
func DefaultConfig() Config {
	p := atomic.DefaultConfig()
	p.MaxOpen = 1
	p.MaxIdle = 1
	return Config{TxLock: "immediate", BusyTimeout: 5 * time.Second, Pool: p}
}

// Validate rejects implicit URI parameters and inconsistent pool policies.
func (c Config) Validate() error {
	if c.Path == "" || strings.ContainsAny(c.Path, "\x00?\n\r") || strings.HasPrefix(c.Path, "file:") {
		return &ConfigError{"Path", "literal file path or :memory: required"}
	}
	if c.ReadOnly && c.Path == ":memory:" {
		return &ConfigError{"ReadOnly", "requires an existing file"}
	}
	if c.TxLock != "immediate" && c.TxLock != "deferred" && c.TxLock != "exclusive" {
		return &ConfigError{"TxLock", "unsupported"}
	}
	if c.ReadOnly && c.TxLock != "deferred" {
		return &ConfigError{"TxLock", "read-only requires deferred"}
	}
	if c.BusyTimeout < 0 || c.BusyTimeout > math.MaxInt32*time.Millisecond || c.BusyTimeout%time.Millisecond != 0 {
		return &ConfigError{"BusyTimeout", "must be a whole number of milliseconds from 0 to 2147483647"}
	}
	if err := c.Pool.Validate(); err != nil {
		return err
	}
	if (!c.ReadOnly || c.Path == ":memory:") && c.Pool.MaxOpen != 1 {
		return &ConfigError{"Pool.MaxOpen", "requires one connection"}
	}
	return nil
}

type connector struct {
	dsn string
	drv *native.Driver
}

func (c connector) Connect(ctx context.Context) (driver.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return c.drv.Open(c.dsn)
}
func (c connector) Driver() driver.Driver { return c.drv }

// Connector captures validated per-connection parameters without opening files.
func Connector(c Config) (driver.Connector, error) {
	if e := c.Validate(); e != nil {
		return nil, e
	}
	path := c.Path
	var dsn string
	q := url.Values{"_txlock": {c.TxLock}, "_pragma": {"busy_timeout(" + strconv.FormatInt(c.BusyTimeout.Milliseconds(), 10) + ")"}}
	if path == ":memory:" {
		dsn = "file::memory:"
	} else {
		prefix := "file:"
		if strings.HasPrefix(path, "/") {
			prefix = "file://"
		}
		dsn = prefix + (&url.URL{Path: path}).EscapedPath()
	}
	if c.ReadOnly {
		q.Set("mode", "ro")
	} else {
		q.Set("mode", "rwc")
	}
	if path == ":memory:" {
		q.Set("mode", "memory")
	}
	return connector{dsn: dsn + "?" + q.Encode(), drv: &native.Driver{}}, nil
}

// Open creates and pings an owned SQLite pool; no second reader is implicit.
func Open(ctx context.Context, c Config) (*atomic.Pool, error) {
	if ctx == nil {
		return nil, atomic.ErrNilContext
	}
	connector, e := Connector(c)
	if e != nil {
		return nil, e
	}
	return atomic.Open(ctx, c.Pool, connector)
}
