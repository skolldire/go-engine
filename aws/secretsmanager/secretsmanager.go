// Package secretsmanager creates and retrieves text secrets from AWS Secrets Manager.
package secretsmanager

import (
	"context"
	"regexp"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/skolldire/go-engine/aws/core"
)

// Config optionally restricts lookups to a secret name prefix.
type Config struct {
	Prefix string `json:"prefix" mapstructure:"prefix"`
}

// ConfigError describes invalid settings or input.
type ConfigError = core.ConfigError

// DefaultConfig permits any supported name allowed by the caller's IAM policy.
func DefaultConfig() Config { return Config{} }

var secretName = regexp.MustCompile(`^[A-Za-z0-9_./-]{1,512}$`)

// Validate checks the optional name prefix.
func (c Config) Validate() error {
	if c.Prefix != "" && !secretName.MatchString(c.Prefix) {
		return &ConfigError{Field: "Prefix", Reason: "must match the supported secret name syntax"}
	}
	return nil
}

// Dependencies supplies optional operation middleware.
type Dependencies struct{ Wrap core.Middleware }

// Client creates and reads text secrets.
type Client struct {
	session *core.Session
	native  *secretsmanager.Client
	cfg     Config
	wrap    core.Middleware
}

// New constructs a client without making a request.
func New(session *core.Session, cfg Config, deps Dependencies) (*Client, error) {
	if session == nil || session.Timeout() <= 0 {
		return nil, &ConfigError{Field: "Session", Reason: "a loaded session is required"}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Client{session, secretsmanager.NewFromConfig(session.Raw()), cfg, deps.Wrap}, nil
}

// Raw returns the native client.
func (c *Client) Raw() *secretsmanager.Client { return c.native }

func (c *Client) validateName(name string) error {
	if !secretName.MatchString(name) || !strings.HasPrefix(name, c.cfg.Prefix) {
		return &ConfigError{Field: "Name", Reason: "requires an allowed secret name"}
	}
	return nil
}

// Get reads a text secret by name using its current version.
func (c *Client) Get(ctx context.Context, name string) (string, error) {
	if err := c.validateName(name); err != nil {
		return "", err
	}
	return core.CallRead(ctx, c.session, c.wrap, "read secret", "", func(ctx context.Context) (string, error) {
		result, err := c.native.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{SecretId: aws.String(name)})
		if err != nil {
			return "", err
		}
		if result.SecretString == nil {
			return "", &ConfigError{Field: "SecretString", Reason: "requires a text secret"}
		}
		return *result.SecretString, nil
	})
}

// Resolve handles config references written as ${secret:name}. The loader
// expands references recursively, so escape any such syntax inside the value.
func (c *Client) Resolve(ctx context.Context, reference string) (string, error) {
	name, ok := strings.CutPrefix(reference, "secret:")
	if !ok {
		return "", &ConfigError{Field: "Reference", Reason: "requires the secret: scheme"}
	}
	value, err := c.Get(ctx, name)
	if err != nil {
		return "", err
	}
	return strings.ReplaceAll(value, "${", "$${"), nil
}
