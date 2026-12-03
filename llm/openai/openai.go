// Package openai adapts OpenAI-compatible Chat Completions to the llm port.
package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/skolldire/go-engine/llm"
)

const responseLimit = 1 << 20

// Config selects a complete Chat Completions endpoint and model or deployment.
type Config struct {
	Endpoint     string        `mapstructure:"endpoint"`
	Model        string        `mapstructure:"model"`
	Timeout      time.Duration `mapstructure:"timeout"`
	APIKeyHeader bool          `mapstructure:"api_key_header"`
	JSONMode     bool          `mapstructure:"json_mode"`
}

// DefaultConfig selects the OpenAI endpoint and a 30-second deadline.
func DefaultConfig() Config {
	return Config{Endpoint: "https://api.openai.com/v1/chat/completions", Timeout: 30 * time.Second}
}

// Validate checks the endpoint, model and request deadline.
func (c Config) Validate() error {
	u, err := url.Parse(c.Endpoint)
	if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.Fragment != "" {
		return &llm.ConfigError{Field: "endpoint", Reason: "requires an absolute HTTP or HTTPS URL without user information or a fragment"}
	}
	if strings.TrimSpace(c.Model) == "" {
		return &llm.ConfigError{Field: "model", Reason: "requires a model or deployment name"}
	}
	if c.Timeout <= 0 {
		return &llm.ConfigError{Field: "timeout", Reason: "must be positive"}
	}
	return nil
}

// Dependencies supplies optional HTTP transport settings and per-request credentials.
type Dependencies struct {
	HTTPClient  *http.Client
	Credentials func(context.Context) (string, error)
}

// Client implements the llm port with Chat Completions.
type Client struct {
	cfg         Config
	http        *http.Client
	credentials func(context.Context) (string, error)
}

var _ llm.Provider = (*Client)(nil)

// New configures a client without contacting the endpoint.
func New(cfg Config, deps Dependencies) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if deps.Credentials != nil && !strings.HasPrefix(strings.ToLower(cfg.Endpoint), "https://") {
		return nil, &llm.ConfigError{Field: "endpoint", Reason: "credentials require HTTPS"}
	}
	native := &http.Client{}
	if deps.HTTPClient != nil {
		*native = *deps.HTTPClient
	}
	native.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &Client{cfg: cfg, http: native, credentials: deps.Credentials}, nil
}

// StatusError reports an HTTP failure without including model output or credentials.
type StatusError struct{ Code int }

func (e *StatusError) Error() string { return fmt.Sprintf("llm/openai: HTTP %d", e.Code) }

// Converse sends the prompt and returns the assistant's JSON content.
func (c *Client) Converse(ctx context.Context, in llm.Input) (json.RawMessage, error) {
	if ctx == nil {
		return nil, &llm.ConfigError{Field: "context", Reason: "is required"}
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	body, err := json.Marshal(c.request(in))
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.Endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.credentials != nil {
		token, err := c.credentials(ctx)
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(token) == "" || strings.ContainsAny(token, "\r\n") {
			return nil, &llm.ConfigError{Field: "credentials", Reason: "requires a nonempty key or bearer token"}
		}
		if c.cfg.APIKeyHeader {
			req.Header.Set("api-key", token)
		} else {
			req.Header.Set("Authorization", "Bearer "+token)
		}
	}
	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, &StatusError{Code: res.StatusCode}
	}
	return readResponse(res.Body)
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type request struct {
	Model    string    `json:"model"`
	Messages []message `json:"messages"`
	Format   format    `json:"response_format"`
}

type format struct {
	Type   string        `json:"type"`
	Schema *schemaFormat `json:"json_schema,omitempty"`
}

type schemaFormat struct {
	Name   string          `json:"name"`
	Schema json.RawMessage `json:"schema"`
}

func (c *Client) request(in llm.Input) request {
	out := request{Model: c.cfg.Model, Format: format{Type: "json_schema", Schema: &schemaFormat{"result", in.Schema}}}
	system := in.System
	if c.cfg.JSONMode {
		out.Format = format{Type: "json_object"}
		system = strings.TrimSpace(system + "\nReturn a JSON object matching this schema:\n" + string(in.Schema))
	}
	if system != "" {
		out.Messages = append(out.Messages, message{"system", system})
	}
	out.Messages = append(out.Messages, message{"user", in.Prompt})
	return out
}

func readResponse(r io.Reader) (json.RawMessage, error) {
	body, err := io.ReadAll(io.LimitReader(r, responseLimit+1))
	if err != nil {
		return nil, err
	}
	var response struct {
		Choices []struct {
			FinishReason string `json:"finish_reason"`
			Message      struct {
				Content string `json:"content"`
				Refusal string `json:"refusal"`
			} `json:"message"`
		} `json:"choices"`
	}
	if len(body) > responseLimit || json.Unmarshal(body, &response) != nil || len(response.Choices) != 1 {
		return nil, llm.ErrInvalidResponse
	}
	choice := response.Choices[0]
	if choice.FinishReason != "stop" || choice.Message.Refusal != "" || choice.Message.Content == "" {
		return nil, llm.ErrInvalidResponse
	}
	return json.RawMessage(choice.Message.Content), nil
}
