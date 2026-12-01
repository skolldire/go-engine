package atomic

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"reflect"
	"time"
)

var (
	// ErrInvalidConfig identifies invalid literal configuration.
	ErrInvalidConfig = errors.New("invalid atomic configuration")
	// ErrInvalidCall identifies invalid dependencies or callbacks.
	ErrInvalidCall = errors.New("invalid atomic call")
	// ErrNilContext identifies a nil context.
	ErrNilContext = errors.New("nil atomic context")
	// ErrCommitOutcomeUnknown means an attempted commit failed without proof of its outcome.
	ErrCommitOutcomeUnknown = errors.New("commit outcome unknown")
)

// ConfigError names a field without its supplied value.
type ConfigError struct {
	// Field identifies the invalid field without its supplied value.
	Field string
	// Reason describes the validation failure without secrets.
	Reason string
}

// Error returns a fixed-context validation description.
func (e *ConfigError) Error() string { return "atomic " + e.Field + ": " + e.Reason }

// Unwrap exposes ErrInvalidConfig.
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// CommitError retains the native commit cause without printing it.
type CommitError struct {
	// Cause retains the original driver cause for errors.Is/As.
	Cause error
	// OutcomeUnknown marks an attempted commit whose effect cannot be determined.
	OutcomeUnknown bool
}

// Error does not disclose driver text.
func (e *CommitError) Error() string { return "atomic commit failed" }

// Unwrap preserves the native cause.
func (e *CommitError) Unwrap() error { return e.Cause }

// Is exposes uncertainty only for an attempted commit with unknown outcome.
func (e *CommitError) Is(target error) bool {
	return target == ErrCommitOutcomeUnknown && e.OutcomeUnknown
}

// Config sets pool limits and explicit transaction/startup budgets.
type Config struct {
	// MaxOpen sets the explicit max open; see DefaultConfig, Validate and README.md.
	MaxOpen int `mapstructure:"max_open" json:"max_open"`
	// MaxIdle sets the explicit max idle; see DefaultConfig, Validate and README.md.
	MaxIdle int `mapstructure:"max_idle" json:"max_idle"`
	// MaxLifetime sets the explicit max lifetime; see DefaultConfig, Validate and README.md.
	MaxLifetime time.Duration `mapstructure:"max_lifetime" json:"max_lifetime"`
	// MaxIdleTime sets the explicit max idle time; see DefaultConfig, Validate and README.md.
	MaxIdleTime time.Duration `mapstructure:"max_idle_time" json:"max_idle_time"`
	// OperationTimeout sets the explicit operation timeout; see DefaultConfig, Validate and README.md.
	OperationTimeout time.Duration `mapstructure:"operation_timeout" json:"operation_timeout"`
	// StartupTimeout sets the explicit startup timeout; see DefaultConfig, Validate and README.md.
	StartupTimeout time.Duration `mapstructure:"startup_timeout" json:"startup_timeout"`
}

// DefaultConfig returns bounded defaults without opening a pool.
func DefaultConfig() Config {
	return Config{100, 10, 5 * time.Minute, 0, 30 * time.Second, 5 * time.Second}
}

// Validate checks literals in field order without normalization.
func (c Config) Validate() error {
	switch {
	case c.MaxOpen <= 0:
		return &ConfigError{"MaxOpen", "must be positive"}
	case c.MaxIdle < 0 || c.MaxIdle > c.MaxOpen:
		return &ConfigError{"MaxIdle", "must be within pool capacity"}
	case c.MaxLifetime < 0:
		return &ConfigError{"MaxLifetime", "must be nonnegative"}
	case c.MaxIdleTime < 0:
		return &ConfigError{"MaxIdleTime", "must be nonnegative"}
	case c.OperationTimeout <= 0:
		return &ConfigError{"OperationTimeout", "must be positive"}
	case c.StartupTimeout <= 0:
		return &ConfigError{"StartupTimeout", "must be positive"}
	}
	return nil
}

// DBTX is the native database/sql surface consumed by sqlc-generated queries.
type DBTX interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	PrepareContext(context.Context, string) (*sql.Stmt, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// Pool wraps a native pool. Do not copy it; borrowed DBs remain caller-owned.
type Pool struct {
	db      *sql.DB
	timeout time.Duration
	owned   bool
}

// Open constructs, sizes and pings a pool, closing it on initialization failure.
func Open(ctx context.Context, cfg Config, connector driver.Connector) (*Pool, error) {
	if ctx == nil {
		return nil, ErrNilContext
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if connector == nil {
		return nil, ErrInvalidCall
	}
	v := reflect.ValueOf(connector)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		if v.IsNil() {
			return nil, ErrInvalidCall
		}
	}
	db := sql.OpenDB(connector)
	db.SetMaxOpenConns(cfg.MaxOpen)
	db.SetMaxIdleConns(cfg.MaxIdle)
	db.SetConnMaxLifetime(cfg.MaxLifetime)
	db.SetConnMaxIdleTime(cfg.MaxIdleTime)
	startup, cancel := context.WithTimeout(ctx, cfg.StartupTimeout)
	defer cancel()
	if err := db.PingContext(startup); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return &Pool{db: db, timeout: cfg.OperationTimeout, owned: true}, nil
}

// Borrow captures db without configuring, pinging or taking ownership of it.
func Borrow(db *sql.DB) (*Pool, error) {
	if db == nil {
		return nil, ErrInvalidCall
	}
	return &Pool{db: db}, nil
}

// DB returns the native pool; its queries retain the caller's context budgets.
func (p *Pool) DB() *sql.DB { return p.db }

// DBTX returns the unwrapped query surface; callers close rows and statements.
func (p *Pool) DBTX() DBTX { return p.db }

// Check pings without retry; it structurally satisfies health.Checker.
func (p *Pool) Check(ctx context.Context) error {
	if ctx == nil {
		return ErrNilContext
	}
	return p.db.PingContext(ctx)
}

// Stats returns native concurrency-safe pool counters.
func (p *Pool) Stats() sql.DBStats { return p.db.Stats() }

// Close closes only owned pools and follows native blocking/idempotent semantics.
func (p *Pool) Close() error {
	if !p.owned {
		return nil
	}
	return p.db.Close()
}

// Tx executes fn once with an explicit transaction. Failure, panic and Goexit
// trigger rollback. Driver panics propagate; abnormal cleanup errors cannot be
// returned. Nested calls are independent transactions, not savepoints.
func (p *Pool) Tx(ctx context.Context, opts *sql.TxOptions, fn func(context.Context, *sql.Tx) error) (err error) {
	if ctx == nil {
		return ErrNilContext
	}
	if fn == nil {
		return ErrInvalidCall
	}
	if p.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, p.timeout)
		defer cancel()
	}
	if opts != nil {
		copy := *opts
		opts = &copy
	}
	tx, err := p.db.BeginTx(ctx, opts)
	if err != nil {
		return err
	}
	finished := false
	defer func() {
		if !finished {
			_ = tx.Rollback()
		}
	}()
	cleanup := func(cause error) error {
		rb := tx.Rollback()
		finished = true
		if errors.Is(rb, sql.ErrTxDone) {
			rb = nil
		}
		if rb == nil {
			return cause
		}
		return errors.Join(cause, rb)
	}
	if err = fn(ctx, tx); err != nil {
		return cleanup(err)
	}
	if err = ctx.Err(); err != nil {
		return cleanup(err)
	}
	if err = tx.Commit(); err != nil {
		return cleanup(&CommitError{Cause: err, OutcomeUnknown: !errors.Is(err, sql.ErrTxDone)})
	}
	finished = true
	return nil
}
