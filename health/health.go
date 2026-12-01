package health

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"time"
)

var (
	// ErrInvalidConfig identifies invalid health configuration. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrInvalidConfig = errors.New("invalid health configuration")
	// ErrInvalidCall identifies invalid health call. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrInvalidCall = errors.New("invalid health call")
	// ErrNilContext identifies health: nil context. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrNilContext = errors.New("health: nil context")
	// ErrDuplicateCheck identifies health: duplicate check. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrDuplicateCheck = errors.New("health: duplicate check")
	// ErrTooManyChecks identifies health: too many checks. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrTooManyChecks = errors.New("health: too many checks")
	// ErrRegistryFrozen identifies health: registry frozen. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrRegistryFrozen = errors.New("health: registry frozen")
	// ErrNotReady identifies health: not ready. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrNotReady = errors.New("health: not ready")
	// ErrPanic identifies health: checker terminated abnormally. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrPanic = errors.New("health: checker terminated abnormally")
)

// ConfigError identifies an invalid configuration field without including its supplied value; Unwrap exposes ErrInvalidConfig.
type ConfigError struct {
	// Field identifies the invalid configuration field.
	Field string
	// Reason describes the validation failure without the supplied value.
	Reason string
}

// Error returns the error description without adding caller payloads.
func (e *ConfigError) Error() string { return "health: " + e.Field + ": " + e.Reason }

// Unwrap returns the underlying sentinel for errors.Is and errors.As traversal.
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// PanicError retains a private panic value, stack and Goexit marker. Error returns only the fixed sentinel text.
type PanicError struct {
	// Value holds the caller value; PanicError values are private diagnostics.
	Value any
	// Stack contains the captured goroutine stack and must not be published.
	Stack []byte
	// Goexit distinguishes runtime.Goexit from a recovered panic.
	Goexit bool
}

// Error returns the error description without adding caller payloads.
func (e *PanicError) Error() string { return ErrPanic.Error() }

// Is reports whether target matches the local sentinel, for errors.Is traversal.
func (e *PanicError) Is(target error) bool { return target == ErrPanic }

// Config contains explicit construction settings; use DefaultConfig for defaults and Validate for literal validation.
type Config struct {
	// Timeout bounds cooperative operation time; it cannot forcibly stop a callback.
	Timeout time.Duration `mapstructure:"timeout" json:"timeout"`
	// MaxParallel bounds live checker executions across all evaluations.
	MaxParallel int `mapstructure:"max_parallel" json:"max_parallel"`
	// MaxChecks bounds the number of registered checks.
	MaxChecks int `mapstructure:"max_checks" json:"max_checks"`
}

// DefaultConfig returns the documented configuration defaults. Required dependencies and caller-specific fields must still be supplied before construction.
func DefaultConfig() Config { return Config{Timeout: 5 * time.Second, MaxParallel: 4, MaxChecks: 128} }

// Validate checks this literal configuration in declaration order without supplying defaults. Invalid fields return the package configuration error.
func (cfg Config) Validate() error {
	switch {
	case cfg.Timeout <= 0:
		return &ConfigError{"Timeout", "must be positive"}
	case cfg.MaxParallel <= 0:
		return &ConfigError{"MaxParallel", "must be positive"}
	case cfg.MaxChecks <= 0:
		return &ConfigError{"MaxChecks", "must be positive"}
	}
	return nil
}

// Checker checks one dependency using a cooperative context.
type Checker interface {
	// Check probes the dependency with a cooperative deadline context. The registry
	// contains panic/Goexit in its worker; it never forcefully stops the checker.
	Check(context.Context) error
}

// CheckerFunc adapts a function to Checker; the registry owns execution but not external resources.
type CheckerFunc func(context.Context) error

// Check evaluates registered checks and returns a diagnostic report; failed checks are represented in the report rather than as ErrNotReady.
func (f CheckerFunc) Check(ctx context.Context) error { return f(ctx) }

// Status is the public dependency state, independent of the private diagnostic error.
type Status string

// Reason is a public machine-readable health outcome without internal error text.
type Reason string

// CheckResult records one dependency outcome. Err is private to callers and is excluded from JSON.
type CheckResult struct {
	// Name identifies the named entity; validation follows the enclosing contract.
	Name string
	// Status records status in this independent result snapshot.
	Status Status
	// Reason contains a fixed validation or public health reason without supplied secret values.
	Reason Reason
	// Duration records duration in this independent result snapshot.
	Duration time.Duration
	// Err identifies . Match it with errors.Is; returned errors may wrap additional private causes.
	Err error `json:"-"`
}

// Report is an independent health snapshot safe to serialize without internal error causes.
type Report struct {
	// Live records live in this independent result snapshot.
	Live bool
	// Ready records ready in this independent result snapshot.
	Ready bool
	// Checks records checks in this independent result snapshot.
	Checks []CheckResult
}
type entry struct {
	name    string
	checker Checker
	running bool
}

// Registry holds a bounded set of checks, frozen at first evaluation. Do not copy it after New; evaluations are concurrency-safe.
type Registry struct {
	cfg     Config
	mu      sync.Mutex
	checks  []*entry
	frozen  bool
	active  int
	changed chan struct{}
}

// New validates literal configuration and returns an empty bounded registry without starting checks or background goroutines.
func New(cfg Config) (*Registry, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Registry{cfg: cfg, changed: make(chan struct{})}, nil
}

// Register adds a uniquely named checker before the first evaluation. It is safe for concurrent registration and rejects nil, duplicate or excessive checks.
func (r *Registry) Register(name string, c Checker) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.frozen {
		return ErrRegistryFrozen
	}
	if len(name) == 0 || len(name) > 128 {
		return fmt.Errorf("%w: name length must be 1..128 bytes", ErrInvalidCall)
	}
	for i := range len(name) {
		b := name[i]
		allowed := b >= 'A' && b <= 'Z' || b >= 'a' && b <= 'z' || b >= '0' && b <= '9' || b == '_' || b == '.' || b == '-'
		if !allowed {
			return fmt.Errorf("%w: name contains an unsupported byte", ErrInvalidCall)
		}
	}
	if c == nil {
		return fmt.Errorf("%w: checker is nil", ErrInvalidCall)
	}
	value := reflect.ValueOf(c)
	if (value.Kind() == reflect.Pointer || value.Kind() == reflect.Func) && value.IsNil() {
		return fmt.Errorf("%w: checker is nil", ErrInvalidCall)
	}
	for _, existing := range r.checks {
		if existing.name == name {
			return ErrDuplicateCheck
		}
	}
	if len(r.checks) >= r.cfg.MaxChecks {
		return ErrTooManyChecks
	}
	r.checks = append(r.checks, &entry{name: name, checker: c})
	return nil
}

// Live reports process liveness without invoking dependency checks.
func (r *Registry) Live() bool { return true }
