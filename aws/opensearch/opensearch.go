// Package opensearch indexes and searches typed documents in an Amazon OpenSearch Service domain.
package opensearch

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
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"
	"github.com/skolldire/go-engine/aws/core"
)

// Config selects an HTTPS domain endpoint and an existing index.
type Config struct {
	Endpoint string `mapstructure:"endpoint"`
	Index    string `mapstructure:"index"`
}

// ConfigError describes invalid settings or operation input.
type ConfigError = core.ConfigError

// DefaultConfig leaves the endpoint and index for the caller to select.
func DefaultConfig() Config { return Config{} }

var indexName = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,254}$`)

// Validate checks the endpoint and index name.
func (c Config) Validate() error {
	u, err := url.Parse(c.Endpoint)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" ||
		u.RawQuery != "" || u.ForceQuery || (u.Path != "" && u.Path != "/") {
		return &ConfigError{Field: "endpoint", Reason: "must be an HTTPS domain URL without credentials, path, query or fragment"}
	}
	if !indexName.MatchString(c.Index) {
		return &ConfigError{Field: "index", Reason: "must be a lowercase index name"}
	}
	return nil
}

// HTTPClient sends signed requests, using the caller's transport when supplied.
type HTTPClient interface {
	Do(*http.Request) (*http.Response, error)
}

// Dependencies supplies optional transport and operation middleware.
type Dependencies struct {
	HTTP HTTPClient
	Wrap core.Middleware
}

// Client operates on one index with a fixed Go document type.
type Client[T any] struct {
	session *core.Session
	cfg     Config
	deps    Dependencies
	signer  *v4.Signer
}

// New configures the client without contacting AWS.
func New[T any](session *core.Session, cfg Config, deps Dependencies) (*Client[T], error) {
	if session == nil {
		return nil, &ConfigError{Field: "session", Reason: "is required"}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if deps.HTTP == nil {
		deps.HTTP = session.Raw().HTTPClient
		if deps.HTTP == nil {
			deps.HTTP = awshttp.NewBuildableClient()
		}
	}
	cfg.Endpoint = strings.TrimSuffix(cfg.Endpoint, "/")
	return &Client[T]{session: session, cfg: cfg, deps: deps, signer: v4.NewSigner()}, nil
}

// Query combines a text match in one field with exact terms on keyword fields.
// A zero limit selects 20 results. The maximum is 100.
type Query struct {
	Text, Field string
	Terms       map[string]string
	Limit       int
}

// Hit is a matching document and its index ID.
type Hit[T any] struct {
	ID       string `json:"id"`
	Document T      `json:"document"`
}

const maxDocumentBytes = 1 << 20
const maxResponseBytes = 16 << 20

// Index creates or replaces a JSON object at a stable document ID.
func (c *Client[T]) Index(ctx context.Context, id string, document T) error {
	if id == "" || len(id) > 512 || !utf8.ValidString(id) || id == "." || id == ".." {
		return &ConfigError{Field: "id", Reason: "must be a valid document ID of 1 to 512 bytes"}
	}
	payload, err := json.Marshal(document)
	if err != nil {
		return fmt.Errorf("encode document: %w: %w", core.ErrInvalidInput, err)
	}
	if len(payload) > maxDocumentBytes || payload[0] != '{' {
		return &ConfigError{Field: "document", Reason: "must be a JSON object of at most 1 MiB"}
	}
	_, err = c.request(ctx, core.Call[[]byte], "index document", http.MethodPut, "/_doc/"+url.PathEscape(id), payload)
	return err
}

type clause map[string]map[string]string

// Search returns the first page of matching documents.
func (c *Client[T]) Search(ctx context.Context, query Query) ([]Hit[T], error) {
	text := strings.TrimSpace(query.Text)
	if len(text) > 1024 || len(query.Field) > 256 || len(query.Terms) > 20 || query.Limit < 0 || query.Limit > 100 ||
		(text != "" && query.Field == "") || (text == "" && len(query.Terms) == 0) {
		return nil, &ConfigError{Field: "query", Reason: "provide a text match with its field or exact terms within the search limits"}
	}
	var filters []clause
	for field, value := range query.Terms {
		if strings.TrimSpace(field) == "" || len(field) > 256 || value == "" || len(value) > 1024 {
			return nil, &ConfigError{Field: "terms", Reason: "each field and value must be nonempty and within the search limits"}
		}
		filters = append(filters, clause{"term": {field: value}})
	}
	var matches []clause
	if text != "" {
		matches = []clause{{"match": {query.Field: text}}}
	}
	if query.Limit == 0 {
		query.Limit = 20
	}
	payload, err := json.Marshal(map[string]any{"size": query.Limit, "query": map[string]any{"bool": struct {
		Must   []clause `json:"must,omitempty"`
		Filter []clause `json:"filter,omitempty"`
	}{matches, filters}}})
	if err != nil {
		return nil, err
	}
	data, err := c.request(ctx, core.CallRead[[]byte], "search documents", http.MethodPost, "/_search", payload)
	if err != nil {
		return nil, err
	}
	return decodeHits[T](data)
}

func decodeHits[T any](data []byte) ([]Hit[T], error) {
	var response struct {
		TimedOut bool `json:"timed_out"`
		Shards   struct {
			Failed int `json:"failed"`
		} `json:"_shards"`
		Hits struct {
			Items []struct {
				ID     string `json:"_id"`
				Source *T     `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}
	if err := json.Unmarshal(data, &response); err != nil {
		return nil, fmt.Errorf("decode OpenSearch response: %w", err)
	}
	if response.TimedOut {
		return nil, core.ErrTimeout
	}
	if response.Shards.Failed != 0 || response.Hits.Items == nil {
		return nil, errors.New("OpenSearch returned incomplete search results")
	}
	hits := make([]Hit[T], 0, len(response.Hits.Items))
	for _, item := range response.Hits.Items {
		if item.ID == "" || item.Source == nil {
			return nil, errors.New("OpenSearch hit is missing its ID or document")
		}
		hits = append(hits, Hit[T]{ID: item.ID, Document: *item.Source})
	}
	return hits, nil
}

func (c *Client[T]) request(ctx context.Context, call func(context.Context, *core.Session, core.Middleware, string, string, func(context.Context) ([]byte, error)) ([]byte, error), operation, method, path string, payload []byte) ([]byte, error) {
	return call(ctx, c.session, c.deps.Wrap, operation, c.cfg.Index, func(ctx context.Context) ([]byte, error) {
		req, err := http.NewRequestWithContext(ctx, method, c.cfg.Endpoint+"/"+c.cfg.Index+path, bytes.NewReader(payload))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		credentials, err := c.session.Raw().Credentials.Retrieve(ctx)
		if err != nil {
			return nil, err
		}
		hash := sha256.Sum256(payload)
		if err := c.signer.SignHTTP(ctx, credentials, req, hex.EncodeToString(hash[:]), "es", c.session.Region(), time.Now()); err != nil {
			return nil, err
		}
		res, err := c.deps.HTTP.Do(req)
		if err != nil {
			return nil, err
		}
		defer func() { _ = res.Body.Close() }()
		if res.StatusCode < 200 || res.StatusCode >= 300 {
			return nil, responseError(res.StatusCode)
		}
		data, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBytes+1))
		if len(data) > maxResponseBytes {
			return nil, errors.New("OpenSearch response exceeds 16 MiB")
		}
		return data, err
	})
}

func responseError(status int) error {
	var sentinel error
	switch status {
	case http.StatusBadRequest:
		sentinel = core.ErrInvalidInput
	case http.StatusUnauthorized, http.StatusForbidden:
		sentinel = core.ErrAccessDenied
	case http.StatusNotFound:
		sentinel = core.ErrNotFound
	case http.StatusRequestTimeout, http.StatusGatewayTimeout:
		sentinel = core.ErrTimeout
	case http.StatusTooManyRequests:
		sentinel = core.ErrThrottled
	default:
		return fmt.Errorf("OpenSearch returned HTTP %d", status)
	}
	return fmt.Errorf("OpenSearch returned HTTP %d: %w", status, sentinel)
}
