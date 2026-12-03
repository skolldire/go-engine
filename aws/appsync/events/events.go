// Package events publishes typed JSON events to AWS AppSync channels over HTTP.
package events

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"time"

	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"
	"github.com/skolldire/go-engine/aws/core"
)

// ErrRejected indicates that AppSync did not acknowledge the event.
var ErrRejected = errors.New("AppSync did not accept the event")

// Config selects the HTTP endpoint of an existing Event API.
type Config struct {
	Endpoint string `mapstructure:"endpoint"`
}

// ConfigError identifies invalid settings or input.
type ConfigError = core.ConfigError

// DefaultConfig leaves the endpoint for the caller to select.
func DefaultConfig() Config { return Config{} }

// Validate requires HTTPS, with HTTP allowed for loopback emulators.
func (c Config) Validate() error {
	u, err := url.Parse(c.Endpoint)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Fragment != "" || u.RawQuery != "" || u.ForceQuery ||
		(u.EscapedPath() != "" && u.EscapedPath() != "/") {
		return &ConfigError{Field: "endpoint", Reason: "must be an Event API origin without credentials, path, query or fragment"}
	}
	ip, _ := netip.ParseAddr(u.Hostname())
	loopback := ip.IsLoopback() || strings.EqualFold(u.Hostname(), "localhost")
	if u.Scheme != "https" && (u.Scheme != "http" || !loopback) {
		return &ConfigError{Field: "endpoint", Reason: "requires HTTPS except on loopback"}
	}
	return nil
}

// Channel is a concrete AppSync path beginning with a namespace.
type Channel string

var channelPath = regexp.MustCompile(`^(?:/[a-zA-Z0-9-]{1,50}){1,5}$`)

// Validate checks the channel path for a publish operation.
func (c Channel) Validate() error {
	if !channelPath.MatchString(string(c)) {
		return &ConfigError{Field: "channel", Reason: "requires 1 to 5 slash-prefixed segments of at most 50 letters, digits or hyphens"}
	}
	return nil
}

// HTTPClient sends signed HTTP requests.
type HTTPClient interface {
	Do(*http.Request) (*http.Response, error)
}

// Dependencies supplies an optional transport and middleware.
type Dependencies struct {
	HTTP HTTPClient
	Wrap core.Middleware
}

// Client publishes events of a fixed Go type to an Event API.
type Client[T any] struct {
	session  *core.Session
	endpoint string
	deps     Dependencies
	signer   *v4.Signer
}

// New configures the publisher without contacting AWS.
func New[T any](session *core.Session, cfg Config, deps Dependencies) (*Client[T], error) {
	if session == nil {
		return nil, &ConfigError{Field: "session", Reason: "is required"}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if deps.HTTP == nil {
		deps.HTTP = session.Raw().HTTPClient
	}
	if deps.HTTP == nil {
		deps.HTTP = awshttp.NewBuildableClient()
	}
	return &Client[T]{session: session, endpoint: strings.TrimSuffix(cfg.Endpoint, "/") + "/event", deps: deps, signer: v4.NewSigner()}, nil
}

const maxEventBytes = 240000

// Publish serializes one event, signs the request with AWS IAM and checks the
// per-event acknowledgement before reporting success.
func (c *Client[T]) Publish(ctx context.Context, channel Channel, event T) error {
	if err := channel.Validate(); err != nil {
		return err
	}
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("encode event: %w: %w", core.ErrInvalidInput, err)
	}
	if len(data) > maxEventBytes {
		return &ConfigError{Field: "event", Reason: "exceeds 240 KB"}
	}
	payload, err := json.Marshal(struct {
		Channel Channel   `json:"channel"`
		Events  [1]string `json:"events"`
	}{channel, [1]string{string(data)}})
	if err != nil {
		return err
	}
	_, err = core.Call(ctx, c.session, c.deps.Wrap, "publish AppSync event", string(channel), func(ctx context.Context) (struct{}, error) {
		return struct{}{}, c.send(ctx, payload)
	})
	return err
}

func (c *Client[T]) send(ctx context.Context, payload []byte) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	creds, err := c.session.Raw().Credentials.Retrieve(ctx)
	if err != nil {
		return err
	}
	hash := sha256.Sum256(payload)
	if err := c.signer.SignHTTP(ctx, creds, req, hex.EncodeToString(hash[:]), "appsync", c.session.Region(), time.Now()); err != nil {
		return err
	}
	response, err := c.deps.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return responseError(response.StatusCode)
	}
	var receipt struct {
		Successful []struct {
			Identifier string
			Index      *int
		}
		Failed []json.RawMessage
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 64<<10)).Decode(&receipt); err != nil {
		return fmt.Errorf("decode publish acknowledgement: %w", err)
	}
	if len(receipt.Failed) != 0 || len(receipt.Successful) != 1 {
		return ErrRejected
	}
	ack := receipt.Successful[0]
	if ack.Identifier == "" || ack.Index == nil || *ack.Index != 0 {
		return ErrRejected
	}
	return nil
}

func responseError(status int) error {
	var reason error
	switch status {
	case http.StatusBadRequest:
		reason = core.ErrInvalidInput
	case http.StatusUnauthorized, http.StatusForbidden:
		reason = core.ErrAccessDenied
	case http.StatusNotFound:
		reason = core.ErrNotFound
	case http.StatusTooManyRequests:
		reason = core.ErrThrottled
	case http.StatusRequestTimeout, http.StatusGatewayTimeout:
		reason = core.ErrTimeout
	default:
		return fmt.Errorf("AppSync returned HTTP %d", status)
	}
	return fmt.Errorf("AppSync returned HTTP %d: %w", status, reason)
}
