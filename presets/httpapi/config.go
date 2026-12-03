// Package httpapi assembles explicit HTTP handlers and owns only its HTTP servers.
// It constructs no engine or external resources; see README.md for assembly.
package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/skolldire/go-engine/router"
	"github.com/skolldire/go-engine/router/middleware"
	"github.com/skolldire/go-engine/router/operations"
)

var (
	// ErrInvalidConfig identifies invalid preset configuration/dependencies.
	ErrInvalidConfig = errors.New("invalid httpapi configuration")
	// ErrInvalidCall identifies invalid Run/RunListeners arguments.
	ErrInvalidCall = errors.New("invalid httpapi call")
	// ErrAlreadyStarted identifies a second valid execution attempt.
	ErrAlreadyStarted = errors.New("httpapi already started")
)

// ConfigError names the invalid field without its value and wraps ErrInvalidConfig.
type ConfigError struct {
	// Field identifies the invalid configuration field.
	Field string
	// Reason describes the validation failure without the supplied value.
	Reason string
}

// Error returns the error description without adding caller payloads.
func (e *ConfigError) Error() string { return "httpapi: " + e.Field + ": " + e.Reason }

// Unwrap returns the underlying sentinel for errors.Is and errors.As traversal.
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// RequestIDConfig controls API request IDs; generation is a borrowed dependency.
type RequestIDConfig struct {
	// Enabled supplies enabled for RequestIDConfig; the enclosing type defines validation and ownership.
	Enabled bool `mapstructure:"enabled" json:"enabled"`
	// Header names the HTTP header selected explicitly by configuration.
	Header string `mapstructure:"header" json:"header"`
	// AcceptIncoming explicitly opts into trusting valid incoming request IDs.
	AcceptIncoming bool `mapstructure:"accept_incoming" json:"accept_incoming"`
}

// Route is one borrowed business handler registered before the mux is frozen.
type Route struct {
	// Method selects an uppercase HTTP method or the documented any-method case.
	Method string
	// Host selects the explicit route host group.
	Host string
	// Pattern uses native ServeMux path syntax without embedded method/host.
	Pattern string
	// Handler supplies handler for Route; the enclosing type defines validation and ownership.
	Handler http.Handler
}

// Config is literal policy. Disabled operation settings are ignored.
type Config struct {
	// Router supplies router for Config; the enclosing type defines validation and ownership.
	Router router.Config `mapstructure:"router" json:"router"`
	// Server supplies server for Config; the enclosing type defines validation and ownership.
	Server router.ServerConfig `mapstructure:"server" json:"server"`
	// EnableOperations enables the separately configured operations handler and server.
	EnableOperations bool `mapstructure:"enable_operations" json:"enable_operations"`
	// OperationsRouter supplies operations router for Config; the enclosing type defines validation and ownership.
	OperationsRouter router.Config `mapstructure:"operations_router" json:"operations_router"`
	// OperationsServer supplies operations server for Config; the enclosing type defines validation and ownership.
	OperationsServer router.ServerConfig `mapstructure:"operations_server" json:"operations_server"`
	// Operations supplies operations for Config; the enclosing type defines validation and ownership.
	Operations operations.Config `mapstructure:"operations" json:"operations"`
	// RequestID supplies request id for Dependencies; the enclosing type defines validation and ownership.
	RequestID RequestIDConfig `mapstructure:"request_id" json:"request_id"`
	// EnableRecovery requires an explicit panic callback when enabled.
	EnableRecovery bool `mapstructure:"enable_recovery" json:"enable_recovery"`
	// MaxBodyBytes bounds API request bodies. Zero disables the limit.
	MaxBodyBytes int64 `mapstructure:"max_body_bytes" json:"max_body_bytes"`
	// RequestTimeout bounds the API context cooperatively and never writes a timeout response.
	RequestTimeout time.Duration `mapstructure:"request_timeout" json:"request_timeout"`
}

// Dependencies are borrowed; callbacks and handlers must be safe for concurrent serving.
type Dependencies struct {
	// Routes contains explicit route registrations copied during construction.
	Routes []Route
	// Middleware contains borrowed API middleware factories in outer-to-inner order.
	Middleware []router.Middleware
	// OperationsMiddleware contains borrowed middleware factories for operations only.
	OperationsMiddleware []router.Middleware
	// Health is the borrowed health evaluator; operational construction does not execute checks.
	Health operations.Health
	// Metrics is the optional borrowed /metrics handler.
	Metrics http.Handler
	// GenerateRequestID optionally supplies the request ID generator; construction does not invoke it.
	GenerateRequestID func() string
	// OnPanic is a borrowed recovery callback; it must not expose recovered values or replace committed responses.
	OnPanic func(http.ResponseWriter, *http.Request, any)
}

// DefaultConfig returns explicit defaults; host allowlists and Listen remain required.
func DefaultConfig() Config {
	opsServer := router.DefaultServerConfig()
	opsServer.WriteTimeout = 45 * time.Second
	return Config{MaxBodyBytes: 16 << 20, Server: router.DefaultServerConfig(), EnableOperations: true, OperationsServer: opsServer, Operations: operations.DefaultConfig(), RequestID: RequestIDConfig{Enabled: true, Header: "X-Request-ID"}, EnableRecovery: true}
}
func delegated(field string, err error) error {
	if err == nil {
		return nil
	}
	return errors.Join(&ConfigError{field, "invalid delegated configuration"}, err)
}

// Validate delegates tool validation without callbacks/I/O and checks cross-budgets.
func (c Config) Validate() error {
	if _, e := router.NewPolicy(c.Router); e != nil {
		return delegated("Router", e)
	}
	if e := c.Server.Validate(); e != nil {
		return delegated("Server", e)
	}
	if c.EnableOperations {
		if _, e := router.NewPolicy(c.OperationsRouter); e != nil {
			return delegated("OperationsRouter", e)
		}
		if e := c.OperationsServer.Validate(); e != nil {
			return delegated("OperationsServer", e)
		}
		if e := c.Operations.Validate(); e != nil {
			return delegated("Operations", e)
		}
	}
	if c.RequestID.Enabled {
		if _, e := middleware.RequestID(middleware.RequestIDConfig{Header: c.RequestID.Header}); e != nil {
			return delegated("RequestID", e)
		}
	}
	if c.MaxBodyBytes < 0 {
		return &ConfigError{"MaxBodyBytes", "must be nonnegative"}
	}
	if c.RequestTimeout < 0 {
		return &ConfigError{"RequestTimeout", "must be nonnegative"}
	}
	if c.RequestTimeout > 0 && c.Server.WriteTimeout > 0 && c.Server.WriteTimeout <= c.RequestTimeout {
		return &ConfigError{"Server.WriteTimeout", "must exceed RequestTimeout or be unlimited"}
	}
	if c.EnableOperations && c.Operations.Pprof && c.OperationsServer.WriteTimeout > 0 && c.OperationsServer.WriteTimeout <= c.Operations.MaxProfileDuration {
		return &ConfigError{"OperationsServer.WriteTimeout", "must exceed MaxProfileDuration or be unlimited"}
	}
	return nil
}
func copyPolicy(c router.Config) router.Config {
	c.AllowedHosts = append([]string(nil), c.AllowedHosts...)
	c.TrustedProxies = append([]string(nil), c.TrustedProxies...)
	if c.CORS != nil {
		x := *c.CORS
		x.Origins = append([]string(nil), x.Origins...)
		x.Methods = append([]string(nil), x.Methods...)
		x.Headers = append([]string(nil), x.Headers...)
		x.ExposedHeaders = append([]string(nil), x.ExposedHeaders...)
		c.CORS = &x
	}
	return c
}
