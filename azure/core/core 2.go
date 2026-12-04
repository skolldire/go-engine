// Package core configures shared Azure credentials for SDK and HTTP adapters.
package core

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
)

// CognitiveServicesScope is the Entra audience for public-cloud Azure OpenAI.
const CognitiveServicesScope = "https://cognitiveservices.azure.com/.default"

// Mode selects the Azure Identity credential to use.
type Mode string

const (
	// DefaultAzureCredential uses the official Azure Identity credential chain.
	DefaultAzureCredential Mode = "default"
	// ManagedIdentity uses only a managed identity.
	ManagedIdentity Mode = "managed_identity"
)

// Config selects the credential and the token acquisition deadline.
type Config struct {
	Mode     Mode          `mapstructure:"mode"`
	ClientID string        `mapstructure:"client_id"`
	Timeout  time.Duration `mapstructure:"timeout"`
}

// DefaultConfig selects the default credential chain and a bounded deadline.
func DefaultConfig() Config {
	return Config{Mode: DefaultAzureCredential, Timeout: 10 * time.Second}
}

// Validate checks the credential settings.
func (c Config) Validate() error {
	switch c.Mode {
	case DefaultAzureCredential:
		if c.ClientID != "" {
			return &ConfigError{Field: "client_id", Reason: "configure the chain through Azure Identity or select managed_identity"}
		}
	case ManagedIdentity:
		if strings.ContainsFunc(c.ClientID, isSpaceOrControl) {
			return &ConfigError{Field: "client_id", Reason: "must contain an identity client ID without whitespace"}
		}
	default:
		return &ConfigError{Field: "mode", Reason: "must be default or managed_identity"}
	}
	if c.Timeout <= 0 {
		return &ConfigError{Field: "timeout", Reason: "must be positive"}
	}
	return nil
}

// ConfigError identifies a rejected credential setting.
type ConfigError struct{ Field, Reason string }

func (e *ConfigError) Error() string { return fmt.Sprintf("azure/core: %s: %s", e.Field, e.Reason) }

// Dependencies supplies an optional HTTP client for the Azure Identity pipeline.
type Dependencies struct {
	HTTPClient *http.Client
}

// Session holds one Azure credential and reuses its SDK token cache.
type Session struct {
	credential azcore.TokenCredential
	timeout    time.Duration
}

// New selects and configures the credential. Token acquisition is lazy.
func New(cfg Config, deps Dependencies) (*Session, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	var options azcore.ClientOptions
	if deps.HTTPClient != nil {
		options.Transport = deps.HTTPClient
	}
	var credential azcore.TokenCredential
	var err error
	if cfg.Mode == ManagedIdentity {
		managed := azidentity.ManagedIdentityCredentialOptions{ClientOptions: options}
		if cfg.ClientID != "" {
			managed.ID = azidentity.ClientID(cfg.ClientID)
		}
		credential, err = azidentity.NewManagedIdentityCredential(&managed)
	} else {
		credential, err = azidentity.NewDefaultAzureCredential(&azidentity.DefaultAzureCredentialOptions{ClientOptions: options})
	}
	if err != nil {
		return nil, classify(err)
	}
	return &Session{credential: credential, timeout: cfg.Timeout}, nil
}

// Raw returns the SDK credential for Azure clients that accept azcore.TokenCredential.
func (s *Session) Raw() azcore.TokenCredential { return s.credential }

// TokenSource binds the session to an audience. Call the returned function
// for each request so Azure Identity can reuse or renew the cached token.
func (s *Session) TokenSource(scope string) (func(context.Context) (string, error), error) {
	if s == nil || s.credential == nil {
		return nil, &ConfigError{Field: "session", Reason: "requires a configured session"}
	}
	if scope == "" || strings.ContainsFunc(scope, isSpaceOrControl) {
		return nil, &ConfigError{Field: "scope", Reason: "requires a nonempty scope without whitespace"}
	}
	return func(ctx context.Context) (string, error) {
		if ctx == nil {
			return "", &ConfigError{Field: "context", Reason: "is required"}
		}
		if err := ctx.Err(); err != nil {
			return "", err
		}
		ctx, cancel := context.WithTimeout(ctx, s.timeout)
		defer cancel()
		token, err := s.credential.GetToken(ctx, policy.TokenRequestOptions{Scopes: []string{scope}})
		if err != nil {
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			return "", classify(err)
		}
		if token.Token == "" || strings.ContainsFunc(token.Token, isSpaceOrControl) || !token.ExpiresOn.After(time.Now()) {
			return "", ErrAuthentication
		}
		return token.Token, nil
	}, nil
}

func isSpaceOrControl(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }

var (
	// ErrAuthentication identifies an unavailable or rejected credential.
	ErrAuthentication = errors.New("azure/core: authentication failed")
	// ErrThrottled identifies a rate limit at the identity endpoint.
	ErrThrottled = errors.New("azure/core: token request throttled")
	// ErrUnavailable identifies a failure at the identity endpoint.
	ErrUnavailable = errors.New("azure/core: identity endpoint unavailable")
)

type credentialError struct {
	kind  error
	cause error
}

func (e *credentialError) Error() string        { return e.kind.Error() }
func (e *credentialError) Is(target error) bool { return target == e.kind }
func (e *credentialError) Unwrap() error        { return e.cause }

func classify(err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	var authErr *azidentity.AuthenticationFailedError
	var responseErr *azcore.ResponseError
	var status int
	switch {
	case errors.As(err, &authErr) && authErr.RawResponse != nil:
		status = authErr.RawResponse.StatusCode
	case errors.As(err, &responseErr):
		status = responseErr.StatusCode
	}
	kind := ErrAuthentication
	if status == http.StatusTooManyRequests {
		kind = ErrThrottled
	} else if status >= 500 {
		kind = ErrUnavailable
	}
	return &credentialError{kind: kind, cause: err}
}
