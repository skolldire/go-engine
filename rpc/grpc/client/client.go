package client

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/skolldire/go-engine/rpc/grpc/internal/transport"
	"google.golang.org/grpc"
	"google.golang.org/grpc/connectivity"
)

var (
	// ErrInvalidConfig identifies a rejected client configuration.
	ErrInvalidConfig = errors.New("invalid gRPC client configuration")
	// ErrConnection identifies a client connection that could not be opened.
	ErrConnection = errors.New("gRPC connection failed")
	// ErrTimeoutConnect identifies a connection readiness deadline.
	ErrTimeoutConnect = errors.New("gRPC connection readiness timed out")
	// ErrNilContext identifies a missing caller context.
	ErrNilContext = errors.New("gRPC client context is nil")
)

// ConfigError identifies an invalid field and wraps ErrInvalidConfig.
type ConfigError struct {
	Field  string
	Reason string
}

func (e *ConfigError) Error() string { return "gRPC client " + e.Field + ": " + e.Reason }
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// TLSConfig configures the client's transport security.
type TLSConfig transport.TLSConfig

// Config configures a connection and bounded unary calls.
type Config struct {
	Target         string        `mapstructure:"target" json:"target"`
	ConnectTimeout time.Duration `mapstructure:"connect_timeout" json:"connect_timeout"`
	CallTimeout    time.Duration `mapstructure:"call_timeout" json:"call_timeout"`
	WaitForReady   bool          `mapstructure:"wait_for_ready" json:"wait_for_ready"`
	MaxRecvBytes   int           `mapstructure:"max_recv_bytes" json:"max_recv_bytes"`
	MaxSendBytes   int           `mapstructure:"max_send_bytes" json:"max_send_bytes"`
	TLS            TLSConfig     `mapstructure:"tls" json:"tls"`
}

// ClientConfig is the configuration accepted by Open.
type ClientConfig = Config

// DefaultConfig supplies verified TLS, finite timeouts and 4 MiB message limits.
func DefaultConfig() Config {
	return Config{
		ConnectTimeout: 5 * time.Second, CallTimeout: 5 * time.Second,
		MaxRecvBytes: 4 << 20, MaxSendBytes: 4 << 20, TLS: TLSConfig{Mode: "verify"},
	}
}

// Validate checks literal configuration values.
func (c Config) Validate() error {
	switch {
	case c.Target == "" || strings.TrimSpace(c.Target) != c.Target:
		return &ConfigError{"Target", "requires a non-empty target without surrounding whitespace"}
	case c.ConnectTimeout <= 0:
		return &ConfigError{"ConnectTimeout", "must be positive"}
	case c.CallTimeout <= 0:
		return &ConfigError{"CallTimeout", "must be positive"}
	case c.MaxRecvBytes <= 0:
		return &ConfigError{"MaxRecvBytes", "must be positive"}
	case c.MaxSendBytes <= 0:
		return &ConfigError{"MaxSendBytes", "must be positive"}
	}
	if err := transport.TLSConfig(c.TLS).Validate(false); err != nil {
		return &ConfigError{"TLS", err.Error()}
	}
	return nil
}

// Dependencies supplies optional native dial options, including interceptors.
// The Config transport credentials are applied after these options.
type Dependencies struct {
	Options []grpc.DialOption
}

// Client owns a gRPC connection and its configured call deadline.
type Client struct {
	conn        *grpc.ClientConn
	callTimeout time.Duration
}

// Open constructs a connection, optionally waiting until it is ready.
func Open(ctx context.Context, cfg Config, deps Dependencies) (*Client, error) {
	if ctx == nil {
		return nil, ErrNilContext
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	creds, err := transport.TLSConfig(cfg.TLS).Credentials(false)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrConnection, err)
	}
	options := append([]grpc.DialOption(nil), deps.Options...)
	options = append(options, grpc.WithTransportCredentials(creds),
		grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(cfg.MaxRecvBytes), grpc.MaxCallSendMsgSize(cfg.MaxSendBytes)))
	conn, err := grpc.NewClient(cfg.Target, options...)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrConnection, err)
	}
	if cfg.WaitForReady {
		connectCtx, cancel := context.WithTimeout(ctx, cfg.ConnectTimeout)
		defer cancel()
		if err := waitReady(connectCtx, conn); err != nil {
			return nil, errors.Join(err, conn.Close())
		}
	}
	return &Client{conn: conn, callTimeout: cfg.CallTimeout}, nil
}

func waitReady(ctx context.Context, conn *grpc.ClientConn) error {
	conn.Connect()
	for {
		state := conn.GetState()
		switch state {
		case connectivity.Ready:
			return nil
		case connectivity.Shutdown:
			return ErrConnection
		case connectivity.Idle:
			conn.Connect()
		}
		if !conn.WaitForStateChange(ctx, state) {
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return fmt.Errorf("%w: %w", ErrTimeoutConnect, ctx.Err())
			}
			return ctx.Err()
		}
	}
}

// Invoke issues a unary RPC with the configured upper bound on call duration.
func (c *Client) Invoke(ctx context.Context, method string, request, response any, options ...grpc.CallOption) error {
	if ctx == nil {
		return ErrNilContext
	}
	ctx, cancel := context.WithTimeout(ctx, c.callTimeout)
	defer cancel()
	return c.conn.Invoke(ctx, method, request, response, options...)
}

// Connection returns the borrowed native connection for generated stubs and streams.
func (c *Client) Connection() *grpc.ClientConn { return c.conn }

// Close releases the owned connection.
func (c *Client) Close() error { return c.conn.Close() }
