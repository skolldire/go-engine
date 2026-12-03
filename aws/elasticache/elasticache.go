// Package elasticache signs IAM authentication tokens for Amazon ElastiCache.
package elasticache

import (
	"context"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/skolldire/go-engine/aws/core"
)

// ConfigError describes an invalid cache or user identity.
type ConfigError = core.ConfigError

// Config identifies a replication group or serverless cache and its IAM user.
type Config struct {
	CacheName  string `mapstructure:"cache_name"`
	Username   string `mapstructure:"username"`
	Serverless bool   `mapstructure:"serverless"`
}

// DefaultConfig leaves the cache and IAM user for the caller to choose.
func DefaultConfig() Config { return Config{} }

var (
	cacheID = regexp.MustCompile(`^[a-z]([a-z0-9-]{0,38}[a-z0-9])?$`)
	userID  = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9-]*$`)
)

// Validate checks the identities used in the signed request.
func (c Config) Validate() error {
	if !cacheID.MatchString(c.CacheName) || strings.Contains(c.CacheName, "--") {
		return &ConfigError{Field: "cache_name", Reason: "requires a lowercase ElastiCache resource name"}
	}
	if len(c.Username) > 40 || !userID.MatchString(c.Username) {
		return &ConfigError{Field: "username", Reason: "requires the ElastiCache IAM user's ID and name"}
	}
	return nil
}

// Signer creates short-lived tokens using the session's current AWS credentials.
type Signer struct {
	session *core.Session
	cfg     Config
}

// New configures the signer without retrieving AWS credentials.
func New(session *core.Session, cfg Config) (*Signer, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if session == nil || session.Region() == "" {
		return nil, &ConfigError{Field: "region", Reason: "requires an AWS session with a region"}
	}
	return &Signer{session: session, cfg: cfg}, nil
}

const emptyPayloadHash = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

// Token signs one 15-minute token for the configured cache and user.
func (s *Signer) Token(ctx context.Context) (string, error) {
	return core.Call(ctx, s.session, nil, "sign ElastiCache token", s.cfg.CacheName, func(ctx context.Context) (string, error) {
		awsConfig := s.session.Raw()
		credentials, err := awsConfig.Credentials.Retrieve(ctx)
		if err != nil {
			return "", err
		}
		query := url.Values{"Action": {"connect"}, "User": {s.cfg.Username}, "X-Amz-Expires": {"900"}}
		if s.cfg.Serverless {
			query.Set("ResourceType", "ServerlessCache")
		}
		endpoint := url.URL{Scheme: "http", Host: s.cfg.CacheName, Path: "/", RawQuery: query.Encode()}
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
		if err != nil {
			return "", err
		}
		signed, _, err := v4.NewSigner().PresignHTTP(ctx, credentials, request, emptyPayloadHash, "elasticache", s.session.Region(), time.Now())
		return strings.TrimPrefix(signed, "http://"), err
	})
}
