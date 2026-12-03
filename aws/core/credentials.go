package core

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
)

// TemporaryCredentials are the values required to sign AWS requests for a limited time.
type TemporaryCredentials struct {
	AccessKeyID, SecretAccessKey, SessionToken string
	Expires                                    time.Time
}

// CredentialProvider obtains a fresh set of temporary credentials.
type CredentialProvider func(context.Context) (TemporaryCredentials, error)

// WithCredentials derives a session with its own credential cache. The SDK
// coordinates refresh across callers before expiration without a background worker.
func (s *Session) WithCredentials(provider CredentialProvider) (*Session, error) {
	if s == nil {
		return nil, &ConfigError{"Session", "is required"}
	}
	if provider == nil {
		return nil, &ConfigError{"CredentialProvider", "is required"}
	}
	cfg := s.Raw()
	cfg.Credentials = aws.NewCredentialsCache(aws.CredentialsProviderFunc(func(ctx context.Context) (aws.Credentials, error) {
		c, err := provider(ctx)
		if err != nil {
			return aws.Credentials{}, err
		}
		if c.AccessKeyID == "" || c.SecretAccessKey == "" || c.SessionToken == "" || !c.Expires.After(time.Now()) {
			return aws.Credentials{}, &ConfigError{"Credentials", "must contain a key, secret, session token and future expiration"}
		}
		return aws.Credentials{AccessKeyID: c.AccessKeyID, SecretAccessKey: c.SecretAccessKey, SessionToken: c.SessionToken, CanExpire: true, Expires: c.Expires}, nil
	}), func(opts *aws.CredentialsCacheOptions) { opts.ExpiryWindow = time.Minute })
	return &Session{sdk: cfg, config: s.config}, nil
}
