// Package sts derives AWS sessions with automatically renewed IAM role credentials.
package sts

import (
	"context"
	"regexp"
	"time"

	"github.com/aws/aws-sdk-go-v2/credentials/stscreds"
	sdk "github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/skolldire/go-engine/aws/core"
)

// Config selects the IAM role and identifies the temporary session.
type Config struct {
	RoleARN     string        `mapstructure:"role_arn"`
	SessionName string        `mapstructure:"session_name"`
	ExternalID  string        `mapstructure:"external_id"`
	Duration    time.Duration `mapstructure:"duration"`
}

// ConfigError reports invalid configuration without retaining supplied values.
type ConfigError = core.ConfigError

// DefaultConfig requests a one-hour session.
func DefaultConfig() Config { return Config{SessionName: "go-engine", Duration: time.Hour} }

var roleARNPattern = regexp.MustCompile(`^arn:aws(?:-[a-z0-9-]+)?:iam::[0-9]{12}:role/(?:[!-~]+/)?[A-Za-z0-9_+=,.@-]{1,64}$`)
var sessionPattern = regexp.MustCompile(`^[A-Za-z0-9_+=,.@-]{2,64}$`)
var externalIDPattern = regexp.MustCompile(`^[A-Za-z0-9_+=,.@:/-]+$`)

// Validate checks role settings. Zero values for duration and session name select defaults.
func (c Config) Validate() error {
	if !roleARNPattern.MatchString(c.RoleARN) {
		return &ConfigError{Field: "role_arn", Reason: "must identify an IAM role"}
	}
	if c.SessionName != "" && !sessionPattern.MatchString(c.SessionName) {
		return &ConfigError{Field: "session_name", Reason: "must be 2–64 IAM session name characters"}
	}
	if c.Duration != 0 && (c.Duration < 15*time.Minute || c.Duration > 12*time.Hour || c.Duration%time.Second != 0) {
		return &ConfigError{Field: "duration", Reason: "must be whole seconds between 15 minutes and 12 hours"}
	}
	if c.ExternalID != "" && (len(c.ExternalID) < 2 || len(c.ExternalID) > 1224 || !externalIDPattern.MatchString(c.ExternalID)) {
		return &ConfigError{Field: "external_id", Reason: "must be 2–1224 IAM external ID characters"}
	}
	return nil
}

// AssumeRole checks the role at startup and returns a session whose requests
// refresh credentials through the source session as needed.
func AssumeRole(ctx context.Context, source *core.Session, cfg Config) (*core.Session, error) {
	if ctx == nil {
		return nil, &ConfigError{Field: "context", Reason: "is required"}
	}
	if source == nil {
		return nil, &ConfigError{Field: "session", Reason: "is required"}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if cfg.SessionName == "" {
		cfg.SessionName = DefaultConfig().SessionName
	}
	if cfg.Duration == 0 {
		cfg.Duration = DefaultConfig().Duration
	}
	provider := stscreds.NewAssumeRoleProvider(sdk.NewFromConfig(source.Raw()), cfg.RoleARN, func(opts *stscreds.AssumeRoleOptions) {
		opts.RoleSessionName, opts.Duration = cfg.SessionName, cfg.Duration
		if cfg.ExternalID != "" {
			opts.ExternalID = &cfg.ExternalID
		}
	})
	assumed, err := source.WithCredentials(func(ctx context.Context) (core.TemporaryCredentials, error) {
		return core.Call(ctx, source, nil, "assume role", cfg.RoleARN, func(ctx context.Context) (core.TemporaryCredentials, error) {
			c, err := provider.Retrieve(ctx)
			return core.TemporaryCredentials{AccessKeyID: c.AccessKeyID, SecretAccessKey: c.SecretAccessKey, SessionToken: c.SessionToken, Expires: c.Expires}, err
		})
	})
	if err != nil {
		return nil, err
	}
	if _, err := assumed.Raw().Credentials.Retrieve(ctx); err != nil {
		return nil, err
	}
	return assumed, nil
}
