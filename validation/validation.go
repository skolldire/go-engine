package validation

import (
	"context"
	"errors"
	"strings"
)

var (
	// ErrInvalidConfig identifies invalid validation configuration. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrInvalidConfig = errors.New("invalid validation configuration")
	// ErrInvalidCall identifies invalid validation call. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrInvalidCall = errors.New("invalid validation call")
	// ErrNilContext identifies nil validation context. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrNilContext = errors.New("nil validation context")
	// ErrInvalidRule identifies invalid validation rule. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrInvalidRule = errors.New("invalid validation rule")
)

// ConfigError names the rejected field with a fixed reason.
type ConfigError struct {
	// Field identifies the invalid configuration field.
	Field string
	// Reason describes the validation failure without the supplied value.
	Reason string
}

// Error returns the error description without adding caller payloads.
func (e *ConfigError) Error() string { return "validation: " + e.Field + ": " + e.Reason }

// Unwrap returns the underlying sentinel for errors.Is and errors.As traversal.
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// FieldNames values.
const (
	fieldNamesJSON = "json"
	fieldNamesGo   = "go"
)

// Config contains explicit construction settings; use DefaultConfig for defaults and Validate for literal validation.
type Config struct {
	// FieldNames selects how a failing field is named in FieldError.Path:
	// "json" uses the json tag, "go" the Go field name.
	FieldNames string `mapstructure:"field_names" json:"field_names"`
	// RequiredStruct limits Struct to a struct or a pointer to one.
	RequiredStruct bool `mapstructure:"required_struct" json:"required_struct"`
}

// Rule is a named check a struct tag can refer to. value is the field's
// value and param the text after "=" in the tag, empty when there is none.
type Rule func(ctx context.Context, value any, param string) bool

// Dependencies contains explicit injected collaborators. Ownership and concurrency requirements are documented by New and the module README.
type Dependencies struct {
	// Rules supplies rules for Dependencies; the enclosing type defines validation and ownership.
	Rules map[string]Rule
}

// FieldError describes one failed rule. It has no field for the value on
// purpose: a password or a token must not be able to reach a log or an HTTP
// response through a validation error.
type FieldError struct {
	// Path supplies path for Config; the enclosing type defines validation and ownership.
	Path string
	// Rule supplies rule for FieldError; the enclosing type defines validation and ownership.
	Rule string
	// Param supplies param for FieldError; the enclosing type defines validation and ownership.
	Param string
}

// Errors is the error Struct returns when rules fail, in the order the
// library reports them.
type Errors []FieldError

// Error lists each path with its rule, and no value.
func (e Errors) Error() string {
	var b strings.Builder
	b.WriteString("validation failed")
	for i, fe := range e {
		if i == 0 {
			b.WriteString(": ")
		} else {
			b.WriteString("; ")
		}
		b.WriteString(fe.Path)
		b.WriteString(" (")
		b.WriteString(fe.Rule)
		if fe.Param != "" {
			b.WriteString("=")
			b.WriteString(fe.Param)
		}
		b.WriteString(")")
	}
	return b.String()
}

// DefaultConfig returns the documented configuration defaults. Required dependencies and caller-specific fields must still be supplied before construction.
func DefaultConfig() Config { return Config{FieldNames: fieldNamesJSON, RequiredStruct: true} }

// Validate checks this literal configuration in declaration order without supplying defaults. Invalid fields return the package configuration error.
func (cfg Config) Validate() error {
	if cfg.FieldNames != fieldNamesJSON && cfg.FieldNames != fieldNamesGo {
		return &ConfigError{"FieldNames", "must be json or go"}
	}
	return nil
}

// Validator is the port implemented by a struct validation adapter.
type Validator interface {
	Struct(ctx context.Context, value any) error
}
