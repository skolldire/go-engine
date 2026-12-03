package server

import (
	"errors"
	"net"
	"strconv"
	"time"

	"github.com/skolldire/go-engine/rpc/grpc/internal/transport"
	"google.golang.org/grpc"
)

// ErrInvalidConfig identifies a rejected server configuration.
var ErrInvalidConfig = errors.New("invalid gRPC server configuration")

// DefaultShutdownTimeout bounds default graceful shutdown.
const DefaultShutdownTimeout = 15 * time.Second

// ConfigError identifies an invalid field and wraps ErrInvalidConfig.
type ConfigError struct {
	Field  string
	Reason string
}

func (e *ConfigError) Error() string { return "gRPC server " + e.Field + ": " + e.Reason }
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// TLSConfig configures the server's transport security. CAFile enables mutual TLS.
type TLSConfig transport.TLSConfig

// Config configures a single-use gRPC server.
type Config struct {
	Listen               string        `mapstructure:"listen" json:"listen"`
	ShutdownTimeout      time.Duration `mapstructure:"shutdown_timeout" json:"shutdown_timeout"`
	MaxConcurrentStreams uint32        `mapstructure:"max_concurrent_streams" json:"max_concurrent_streams"`
	MaxRecvBytes         int           `mapstructure:"max_recv_bytes" json:"max_recv_bytes"`
	MaxSendBytes         int           `mapstructure:"max_send_bytes" json:"max_send_bytes"`
	TLS                  TLSConfig     `mapstructure:"tls" json:"tls"`
}

// ServerConfig is the configuration accepted by New.
type ServerConfig = Config

// DefaultConfig supplies verified TLS, finite shutdown and stream and message limits.
func DefaultConfig() Config {
	return Config{
		ShutdownTimeout: DefaultShutdownTimeout, MaxConcurrentStreams: 128,
		MaxRecvBytes: 4 << 20, MaxSendBytes: 4 << 20, TLS: TLSConfig{Mode: "verify"},
	}
}

// Validate checks literal configuration values without listening or reading certificates.
func (c Config) Validate() error {
	_, port, err := net.SplitHostPort(c.Listen)
	if _, portErr := strconv.ParseUint(port, 10, 16); err != nil || portErr != nil {
		return &ConfigError{"Listen", "requires a host:port address with a numeric port"}
	}
	switch {
	case c.ShutdownTimeout <= 0:
		return &ConfigError{"ShutdownTimeout", "must be positive"}
	case c.MaxConcurrentStreams == 0:
		return &ConfigError{"MaxConcurrentStreams", "must be positive"}
	case c.MaxRecvBytes <= 0:
		return &ConfigError{"MaxRecvBytes", "must be positive"}
	case c.MaxSendBytes <= 0:
		return &ConfigError{"MaxSendBytes", "must be positive"}
	}
	if err := transport.TLSConfig(c.TLS).Validate(true); err != nil {
		return &ConfigError{"TLS", err.Error()}
	}
	return nil
}

// Dependencies supplies optional native server options, including interceptors.
// Config credentials and limits are applied after these options.
type Dependencies struct {
	Options []grpc.ServerOption
}
