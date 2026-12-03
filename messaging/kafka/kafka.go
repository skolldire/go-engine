package kafka

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"slices"
	"strconv"
	"strings"
	"time"

	wire "github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl"
)

var (
	// ErrInvalidConfig matches invalid client configuration.
	ErrInvalidConfig = errors.New("invalid kafka configuration")
	// ErrInvalidInput matches invalid operation arguments.
	ErrInvalidInput = errors.New("invalid kafka input")
	// ErrNoDLQ indicates that a failed record could not be parked because no DLQ was configured.
	ErrNoDLQ = errors.New("kafka dead-letter topic is not configured")
	// ErrHandlerPanic matches a recovered handler panic.
	ErrHandlerPanic = errors.New("panic in kafka handler")
)

// ConfigError names a rejected setting without including its value.
type ConfigError struct{ Field, Reason string }

func (e *ConfigError) Error() string { return "kafka config " + e.Field + ": " + e.Reason }
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// Config configures one producer and, when GroupID is set, a group consumer.
type Config struct {
	Brokers  []string      `json:"brokers" mapstructure:"brokers"`
	Topic    string        `json:"topic" mapstructure:"topic"`
	GroupID  string        `json:"group_id" mapstructure:"group_id"`
	DLQTopic string        `json:"dlq_topic" mapstructure:"dlq_topic"`
	Timeout  time.Duration `json:"timeout" mapstructure:"timeout"`
}

// DefaultConfig sets the network timeout. Brokers and Topic are required.
func DefaultConfig() Config { return Config{Timeout: 10 * time.Second} }

// Validate checks the literal configuration.
func (cfg Config) Validate() error {
	if len(cfg.Brokers) == 0 {
		return &ConfigError{"Brokers", "requires an address"}
	}
	for _, addr := range cfg.Brokers {
		host, port, err := net.SplitHostPort(addr)
		number, portErr := strconv.ParseUint(port, 10, 16)
		if err != nil || portErr != nil || number == 0 || host == "" || strings.TrimSpace(host) != host {
			return &ConfigError{"Brokers", "requires host:port addresses"}
		}
	}
	if !validTopic(cfg.Topic) {
		return &ConfigError{"Topic", "requires a Kafka topic name"}
	}
	if cfg.DLQTopic != "" && (!validTopic(cfg.DLQTopic) || cfg.DLQTopic == cfg.Topic) {
		return &ConfigError{"DLQTopic", "must be a Kafka topic distinct from Topic"}
	}
	if cfg.GroupID != strings.TrimSpace(cfg.GroupID) {
		return &ConfigError{"GroupID", "must not start or end with whitespace"}
	}
	if cfg.Timeout <= 0 {
		return &ConfigError{"Timeout", "must be positive"}
	}
	return nil
}

func validTopic(name string) bool {
	if name == "" || name == "." || name == ".." || len(name) > 249 {
		return false
	}
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '_', r == '-':
		default:
			return false
		}
	}
	return true
}

// Dependencies provides optional native TLS and SASL settings.
type Dependencies struct {
	TLS            *tls.Config
	SASL           sasl.Mechanism
	InjectHeaders  func(context.Context, map[string]string) map[string]string
	ExtractHeaders func(context.Context, map[string]string) context.Context
}

// Message is a publishable or consumed Kafka record.
type Message struct {
	Topic      string
	Key, Value []byte
	Headers    map[string]string
	Offset     int64
	Partition  int
	Time       time.Time
}

// Handler processes a record. Nil is a successful disposition.
type Handler func(context.Context, Message) error

// Producer publishes confirmed records. Publish can have a partial outcome.
type Producer interface {
	Publish(context.Context, ...Message) error
}

// Consumer subscribes to the configured topic and group.
type Consumer interface {
	Subscribe(context.Context, Handler) error
}

// Client owns a lazy producer. Each subscription owns its own group membership.
type Client struct {
	cfg       Config
	deps      Dependencies
	writer    *wire.Writer
	transport *wire.Transport
	dialer    *wire.Dialer
}

// New validates configuration without network I/O. TLS settings are cloned.
func New(cfg Config, deps Dependencies) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	cfg.Brokers = slices.Clone(cfg.Brokers)
	tlsConfig := deps.TLS.Clone()
	transport := &wire.Transport{TLS: tlsConfig, SASL: deps.SASL, DialTimeout: cfg.Timeout}
	return &Client{
		cfg: cfg, deps: deps,
		writer: &wire.Writer{
			Addr: wire.TCP(cfg.Brokers...), Balancer: &wire.Hash{},
			RequiredAcks: wire.RequireAll, MaxAttempts: 1, BatchTimeout: 10 * time.Millisecond,
			ReadTimeout: cfg.Timeout, WriteTimeout: cfg.Timeout, Transport: transport,
		},
		transport: transport,
		dialer:    &wire.Dialer{TLS: tlsConfig, SASLMechanism: deps.SASL, Timeout: cfg.Timeout},
	}, nil
}

// Publish waits for broker acknowledgement. Failed or canceled batches may have been partly accepted.
func (c *Client) Publish(ctx context.Context, messages ...Message) error {
	if ctx == nil {
		return ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	batch := make([]wire.Message, 0, len(messages))
	for _, m := range messages {
		if m.Topic == "" {
			m.Topic = c.cfg.Topic
		}
		if !validTopic(m.Topic) {
			return fmt.Errorf("message topic: %w", ErrInvalidInput)
		}
		if c.deps.InjectHeaders != nil {
			m.Headers = c.deps.InjectHeaders(ctx, m.Headers)
		}
		headers := make([]wire.Header, 0, len(m.Headers))
		for key, value := range m.Headers {
			headers = append(headers, wire.Header{Key: key, Value: []byte(value)})
		}
		batch = append(batch, wire.Message{Topic: m.Topic, Key: bytes.Clone(m.Key), Value: bytes.Clone(m.Value), Headers: headers, Time: m.Time})
	}
	return c.writer.WriteMessages(ctx, batch...)
}

// Close drains the producer. Cancel subscriptions and wait for them before close.
func (c *Client) Close() error {
	err := c.writer.Close()
	c.transport.CloseIdleConnections()
	return err
}

// Ping probes Kafka protocol connectivity to any configured broker.
func (c *Client) Ping(ctx context.Context) error {
	if ctx == nil {
		return ErrInvalidInput
	}
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	client := wire.Client{Addr: c.writer.Addr, Transport: c.transport}
	_, err := client.ApiVersions(ctx, &wire.ApiVersionsRequest{})
	return err
}
