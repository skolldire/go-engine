package rabbitmq

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/url"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const defaultTimeout = 5 * time.Second

var (
	// ErrInvalidConfig matches invalid client configuration.
	ErrInvalidConfig = errors.New("invalid rabbitmq configuration")
	// ErrConnection matches failures to establish or maintain a connection.
	ErrConnection = errors.New("rabbitmq connection error")
	// ErrInvalidInput matches invalid operation arguments.
	ErrInvalidInput = errors.New("invalid rabbitmq input")
	// ErrPublishFailed means publishing failed or its outcome is uncertain.
	ErrPublishFailed = errors.New("rabbitmq publish failed")
	// ErrUnroutable means the broker returned a mandatory publish.
	ErrUnroutable = errors.New("rabbitmq message was unroutable")
	// ErrHandlerPanic identifies a recovered consumer handler panic.
	ErrHandlerPanic = errors.New("panic in rabbitmq handler")
	// ErrClosed indicates the client has been closed.
	ErrClosed = errors.New("rabbitmq client is closed")
)

// ConfigError names an invalid setting without including its value.
type ConfigError struct{ Field, Reason string }

func (e *ConfigError) Error() string { return "rabbitmq config " + e.Field + ": " + e.Reason }
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// Config configures a lazy AMQP client.
type Config struct {
	URL      string        `json:"url" mapstructure:"url"`
	Timeout  time.Duration `json:"timeout" mapstructure:"timeout"`
	Prefetch int           `json:"prefetch" mapstructure:"prefetch"`
}

// DefaultConfig provides a network timeout and allows one in-flight delivery per consumer.
func DefaultConfig() Config { return Config{Timeout: defaultTimeout, Prefetch: 1} }

// Validate checks configuration without opening a connection.
func (cfg Config) Validate() error {
	parsed, err := url.Parse(cfg.URL)
	if err != nil || (parsed.Scheme != "amqp" && parsed.Scheme != "amqps") || parsed.Hostname() == "" {
		return &ConfigError{"URL", "requires an amqp or amqps URL with a host"}
	}
	if _, err := amqp.ParseURI(cfg.URL); err != nil {
		return &ConfigError{"URL", "invalid AMQP URL"}
	}
	if cfg.Timeout <= 0 {
		return &ConfigError{"Timeout", "must be positive"}
	}
	if cfg.Prefetch < 1 || cfg.Prefetch > 65535 {
		return &ConfigError{"Prefetch", "must be between 1 and 65535"}
	}
	return nil
}

// Dependencies provides optional TLS settings for amqps connections.
type Dependencies struct {
	TLS            *tls.Config
	InjectHeaders  func(context.Context, map[string]any) map[string]any
	ExtractHeaders func(context.Context, map[string]any) context.Context
}

// Message is published to an exchange and routing key. The empty exchange selects RabbitMQ's default exchange.
type Message struct {
	Exchange, RoutingKey string
	Body                 []byte
	Headers              map[string]any
	ContentType, ID      string
}

// Client owns a lazy publisher connection. Each Consume call owns a separate connection.
type Client struct {
	config  Config
	deps    Dependencies
	tls     *tls.Config
	gate    chan struct{}
	done    chan struct{}
	session *session
}

type session struct {
	conn   *amqp.Connection
	socket net.Conn
}

// New validates settings and captures TLS configuration without dialing.
func New(cfg Config, deps Dependencies) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if deps.TLS != nil {
		parsed, _ := url.Parse(cfg.URL)
		if parsed.Scheme != "amqps" {
			return nil, &ConfigError{"TLS", "requires an amqps URL"}
		}
	}
	return &Client{config: cfg, deps: deps, tls: deps.TLS.Clone(), gate: make(chan struct{}, 1), done: make(chan struct{})}, nil
}

func (c *Client) dial(ctx context.Context) (*session, error) {
	var socket net.Conn
	var stop func()
	defer func() {
		if stop != nil {
			stop()
		}
	}()
	conn, err := amqp.DialConfig(c.config.URL, amqp.Config{
		TLSClientConfig: c.tls.Clone(),
		Dial: func(network, addr string) (net.Conn, error) {
			var dialer net.Dialer
			raw, err := dialer.DialContext(ctx, network, addr)
			if err != nil {
				return nil, err
			}
			socket = raw
			stop, err = setDeadline(ctx, raw)
			return raw, err
		},
	})
	if err != nil {
		if socket != nil {
			_ = socket.Close()
		}
		return nil, errors.Join(ErrConnection, ctx.Err(), err)
	}
	return &session{conn: conn, socket: socket}, nil
}

func setDeadline(ctx context.Context, socket net.Conn) (func(), error) {
	deadline, _ := ctx.Deadline()
	if err := socket.SetDeadline(deadline); err != nil {
		return nil, err
	}
	fired := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		_ = socket.SetDeadline(time.Now())
		close(fired)
	})
	return func() {
		if !stop() {
			<-fired
		}
		_ = socket.SetDeadline(time.Time{})
	}, nil
}

func (s *session) close(timeout time.Duration) error {
	if s.conn.IsClosed() {
		return nil
	}
	defer func() { _ = s.socket.Close() }()
	return s.conn.CloseDeadline(time.Now().Add(timeout))
}

// Close shuts down the shared publisher connection. Cancel and join active
// consumers using their contexts before closing the client.
func (c *Client) Close() error {
	c.gate <- struct{}{}
	defer func() { <-c.gate }()
	select {
	case <-c.done:
		return nil
	default:
		close(c.done)
	}
	if c.session == nil {
		return nil
	}
	err := c.session.close(c.config.Timeout)
	c.session = nil
	return err
}

// Ping checks that a connection can be negotiated with the broker.
func (c *Client) Ping(ctx context.Context) error {
	return c.WithChannel(ctx, func(*amqp.Channel) error { return nil })
}

// WithChannel runs a bounded AMQP operation using a channel owned by this call.
// The callback must return synchronously and must not retain the channel.
func (c *Client) WithChannel(ctx context.Context, operation func(*amqp.Channel) error) error {
	if operation == nil {
		return ErrInvalidInput
	}
	return c.withChannel(ctx, func(_ context.Context, channel *amqp.Channel) error { return operation(channel) })
}

func (c *Client) withChannel(ctx context.Context, operation func(context.Context, *amqp.Channel) error) error {
	if ctx == nil {
		return ErrInvalidInput
	}
	ctx, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-c.done:
		return ErrClosed
	case c.gate <- struct{}{}:
	}
	defer func() { <-c.gate }()
	select {
	case <-c.done:
		return ErrClosed
	default:
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if c.session == nil || c.session.conn.IsClosed() {
		s, err := c.dial(ctx)
		if err != nil {
			return err
		}
		c.session = s
	}
	restore, err := setDeadline(ctx, c.session.socket)
	if err != nil {
		_ = c.session.socket.Close()
		c.session = nil
		return errors.Join(ErrConnection, err)
	}
	defer func() {
		restore()
		if ctx.Err() != nil {
			// A synchronous request can still receive a response after cancellation.
			// Do not reuse that protocol stream.
			_ = c.session.socket.Close()
			c.session = nil
		}
	}()
	channel, err := c.session.conn.Channel()
	if err != nil {
		return errors.Join(ErrConnection, ctx.Err(), err)
	}
	defer func() { _ = channel.Close() }()
	err = operation(ctx, channel)
	if err != nil {
		return errors.Join(ctx.Err(), err)
	}
	return nil
}

// Publish writes a persistent, mandatory message and waits for a positive
// publisher confirm. A timeout may leave the publish outcome ambiguous.
func (c *Client) Publish(ctx context.Context, msg Message) error {
	err := c.withChannel(ctx, func(ctx context.Context, ch *amqp.Channel) error {
		if c.deps.InjectHeaders != nil {
			msg.Headers = c.deps.InjectHeaders(ctx, msg.Headers)
		}
		if err := ch.Confirm(false); err != nil {
			return err
		}
		returns := ch.NotifyReturn(make(chan amqp.Return, 1))
		confirmation, err := ch.PublishWithDeferredConfirmWithContext(ctx, msg.Exchange, msg.RoutingKey, true, false, amqp.Publishing{
			Headers: amqp.Table(msg.Headers), ContentType: msg.ContentType,
			DeliveryMode: amqp.Persistent, MessageId: msg.ID, Body: msg.Body,
		})
		if err != nil {
			return err
		}
		ack, err := confirmation.WaitContext(ctx)
		if err != nil {
			return err
		}
		select {
		case _, open := <-returns:
			if open {
				return ErrUnroutable
			}
		default:
		}
		if !ack {
			return fmt.Errorf("negative publisher confirmation")
		}
		return nil
	})
	if err != nil {
		return errors.Join(ErrPublishFailed, err)
	}
	return nil
}
