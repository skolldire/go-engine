// Package rds creates authentication tokens for Amazon RDS database connections.
package rds

import (
	"context"
	"net"
	"regexp"
	"strconv"
	"strings"

	"github.com/aws/aws-sdk-go-v2/feature/rds/auth"
	"github.com/skolldire/go-engine/aws/core"
)

// ConfigError describes invalid token configuration.
type ConfigError = core.ConfigError

// Config identifies the database endpoint and login name. Region comes from the AWS session.
type Config struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Username string `mapstructure:"username"`
}

// DefaultConfig selects the PostgreSQL port.
func DefaultConfig() Config { return Config{Port: 5432} }

var dnsLabel = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$`)

// Validate checks the endpoint, port and database user.
func (c Config) Validate() error {
	if net.ParseIP(c.Host) == nil {
		if len(c.Host) > 253 {
			return &ConfigError{Field: "host", Reason: "requires a database endpoint"}
		}
		for _, label := range strings.Split(c.Host, ".") {
			if !dnsLabel.MatchString(label) {
				return &ConfigError{Field: "host", Reason: "requires a database endpoint"}
			}
		}
	}
	if c.Port < 1 || c.Port > 65535 {
		return &ConfigError{Field: "port", Reason: "must be between 1 and 65535"}
	}
	if strings.TrimSpace(c.Username) == "" || strings.ContainsRune(c.Username, 0) {
		return &ConfigError{Field: "username", Reason: "requires a database user"}
	}
	return nil
}

// Signer creates a token on demand using the session's current AWS credentials.
type Signer struct {
	session *core.Session
	cfg     Config
}

// New configures a signer without retrieving AWS credentials.
func New(session *core.Session, cfg Config) (*Signer, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if session == nil || session.Region() == "" {
		return nil, &ConfigError{Field: "region", Reason: "requires an AWS session with a region"}
	}
	return &Signer{session: session, cfg: cfg}, nil
}

// Token signs a new token. Call it when opening a physical database connection.
func (s *Signer) Token(ctx context.Context) (string, error) {
	return core.Call(ctx, s.session, nil, "sign database token", s.cfg.Host, func(ctx context.Context) (string, error) {
		cfg := s.session.Raw()
		endpoint := net.JoinHostPort(s.cfg.Host, strconv.Itoa(s.cfg.Port))
		token, err := auth.BuildAuthToken(ctx, endpoint, s.session.Region(), s.cfg.Username, cfg.Credentials)
		if err != nil {
			return "", err
		}
		// SigV4 signs an empty path as "/". Serialize that path explicitly
		// for PostgreSQL servers which require it in the token.
		if query, ok := strings.CutPrefix(token, endpoint+"?"); ok {
			token = endpoint + "/?" + query
		}
		return token, nil
	})
}
