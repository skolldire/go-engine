// Package eventbridge publishes Go event details to a named EventBridge bus.
package eventbridge

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/eventbridge"
	"github.com/aws/aws-sdk-go-v2/service/eventbridge/types"
	"github.com/skolldire/go-engine/aws/core"
)

const eventLimit = 256 << 10

// Config binds the publisher to a bus and a producer source.
type Config struct {
	Bus           string `json:"bus" mapstructure:"bus"`
	Source        string `json:"source" mapstructure:"source"`
	MaxEventBytes int    `json:"max_event_bytes" mapstructure:"max_event_bytes"`
}

// ConfigError describes invalid settings or input.
type ConfigError = core.ConfigError

// DefaultConfig selects the default bus and a conservative event size limit.
func DefaultConfig() Config { return Config{Bus: "default", MaxEventBytes: eventLimit} }

var busName = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,256}$`)

// Validate checks names and the event size limit.
func (c Config) Validate() error {
	if !busName.MatchString(c.Bus) {
		return &ConfigError{Field: "Bus", Reason: "requires an EventBridge bus name"}
	}
	if strings.TrimSpace(c.Source) == "" || !utf8.ValidString(c.Source) || strings.HasPrefix(c.Source, "aws.") {
		return &ConfigError{Field: "Source", Reason: "requires a custom event source"}
	}
	if c.MaxEventBytes < 0 || c.MaxEventBytes > eventLimit {
		return &ConfigError{Field: "MaxEventBytes", Reason: "must be between 0 and 262144"}
	}
	return nil
}

// ErrRejected indicates that EventBridge explicitly rejected the entry.
var ErrRejected = errors.New("eventbridge entry rejected")

// ErrUnexpectedResponse indicates a response without an unambiguous entry result.
var ErrUnexpectedResponse = errors.New("eventbridge response did not identify the event")

// Rejection reports the service error code for a rejected event entry.
type Rejection struct {
	Code string
}

func (e *Rejection) Error() string { return ErrRejected.Error() }
func (e *Rejection) Unwrap() error { return ErrRejected }

// Envelope is the event delivered by an EventBridge rule with its default input.
type Envelope[T any] struct {
	ID         string `json:"id"`
	Source     string `json:"source"`
	DetailType string `json:"detail-type"`
	Detail     T      `json:"detail"`
}

// Publisher publishes one event and returns its ID if reported by the bus.
type Publisher interface {
	Publish(context.Context, string, any) (string, error)
}

// Dependencies supplies optional middleware.
type Dependencies struct {
	Wrap          core.Middleware
	InjectHeaders func(context.Context, map[string]string) map[string]string
}

// Client publishes to the configured bus.
type Client struct {
	session *core.Session
	native  *sdk.Client
	cfg     Config
	deps    Dependencies
}

// New constructs a bus-scoped publisher without a network request.
func New(session *core.Session, cfg Config, deps Dependencies) (*Client, error) {
	if session == nil || session.Timeout() <= 0 {
		return nil, &ConfigError{Field: "Session", Reason: "a loaded session is required"}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if cfg.MaxEventBytes == 0 {
		cfg.MaxEventBytes = eventLimit
	}
	return &Client{session: session, native: sdk.NewFromConfig(session.Raw()), cfg: cfg, deps: deps}, nil
}

// Raw returns the native client for provisioning and advanced operations.
func (c *Client) Raw() *sdk.Client { return c.native }

// Publish encodes a JSON object as event detail and sends it in one request.
// An event ID identifies the publish result, not delivery to a rule target.
func (c *Client) Publish(ctx context.Context, detailType string, value any) (string, error) {
	if strings.TrimSpace(detailType) == "" || !utf8.ValidString(detailType) || utf8.RuneCountInString(detailType) > 128 {
		return "", &ConfigError{Field: "DetailType", Reason: "requires a nonempty name of at most 128 characters"}
	}
	detail, err := json.Marshal(value)
	if err != nil {
		return "", errors.Join(core.ErrInvalidInput, err)
	}
	if detail[0] != '{' {
		return "", &ConfigError{Field: "Detail", Reason: "must encode as a JSON object"}
	}
	if c.deps.InjectHeaders != nil && ctx != nil {
		headers := c.deps.InjectHeaders(ctx, make(map[string]string))
		if len(headers) > 0 {
			detail, err = injectDetail(detail, headers)
			if err != nil {
				return "", err
			}
		}
	}
	if len(c.cfg.Source)+len(detailType)+len(detail) > c.cfg.MaxEventBytes {
		return "", &ConfigError{Field: "Detail", Reason: "event exceeds the configured size limit"}
	}
	return core.Call(ctx, c.session, c.deps.Wrap, "publish event", c.cfg.Bus, func(ctx context.Context) (string, error) {
		out, err := c.native.PutEvents(ctx, &sdk.PutEventsInput{Entries: []types.PutEventsRequestEntry{{
			EventBusName: aws.String(c.cfg.Bus), Source: aws.String(c.cfg.Source),
			DetailType: aws.String(detailType), Detail: aws.String(string(detail)),
		}}})
		if err != nil {
			return "", err
		}
		return eventID(out)
	})
}

func eventID(result *sdk.PutEventsOutput) (string, error) {
	if len(result.Entries) != 1 {
		return "", ErrUnexpectedResponse
	}
	entry := result.Entries[0]
	if code := aws.ToString(entry.ErrorCode); code != "" {
		return "", &Rejection{Code: code}
	}
	if result.FailedEntryCount != 0 || aws.ToString(entry.EventId) == "" {
		return "", ErrUnexpectedResponse
	}
	return *entry.EventId, nil
}
