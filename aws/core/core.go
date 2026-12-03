// Package core loads a shared session and defines errors for the AWS adapters.
package core

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdkconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/smithy-go"
)

var (
	// ErrNotFound classifies a missing resource.
	ErrNotFound = errors.New("resource not found")
	// ErrAlreadyExists classifies duplicate resources.
	ErrAlreadyExists = errors.New("resource already exists")
	// ErrAccessDenied classifies permission errors.
	ErrAccessDenied = errors.New("access denied")
	// ErrThrottled classifies service throttling.
	ErrThrottled = errors.New("request throttled")
	// ErrInvalidInput classifies requests rejected as invalid.
	ErrInvalidInput = errors.New("invalid input")
	// ErrTimeout classifies expired operation budgets.
	ErrTimeout = errors.New("request timed out")
)

// Config uses the standard AWS region and credential chain. Endpoint optionally overrides the service endpoint.
type Config struct {
	Region   string        `json:"region" mapstructure:"region"`
	Endpoint string        `json:"endpoint" mapstructure:"endpoint"`
	Timeout  time.Duration `json:"timeout" mapstructure:"timeout"`
}

// ConfigError describes invalid settings without retaining supplied values.
type ConfigError struct{ Field, Reason string }

func (e *ConfigError) Error() string { return "aws/core: " + e.Field + ": " + e.Reason }
func (e *ConfigError) Unwrap() error { return ErrInvalidInput }

// DefaultConfig provides a request timeout and delegates region resolution to the standard chain.
func DefaultConfig() Config { return Config{Timeout: 30 * time.Second} }

// Validate checks the literal settings. A zero timeout selects the default.
func (c Config) Validate() error {
	if c.Timeout < 0 {
		return &ConfigError{"Timeout", "must be nonnegative"}
	}
	if c.Endpoint == "" {
		return nil
	}
	u, err := url.Parse(c.Endpoint)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" ||
		(u.Scheme != "http" && u.Scheme != "https") {
		return &ConfigError{"Endpoint", "must be an absolute HTTP or HTTPS URL without credentials, query or fragment"}
	}
	return nil
}

// Session carries immutable shared settings and the cached standard credential provider.
type Session struct {
	sdk    aws.Config
	config Config
	wrap   Middleware
}

// Load resolves shared AWS configuration.
func Load(ctx context.Context, c Config) (*Session, error) {
	if ctx == nil {
		return nil, &ConfigError{"Context", "is required"}
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if c.Timeout == 0 {
		c.Timeout = DefaultConfig().Timeout
	}
	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()
	options := []func(*sdkconfig.LoadOptions) error{
		sdkconfig.WithRetryer(func() aws.Retryer { return aws.NopRetryer{} }),
	}
	if c.Region != "" {
		options = append(options, sdkconfig.WithRegion(c.Region))
	}
	if c.Endpoint != "" {
		options = append(options, sdkconfig.WithBaseEndpoint(c.Endpoint))
	}
	raw, err := sdkconfig.LoadDefaultConfig(ctx, options...)
	if err != nil {
		return nil, OperationError("load configuration", "", c.Region, err)
	}
	if raw.Region == "" {
		return nil, &ConfigError{"Region", "set the region explicitly or through the AWS configuration chain"}
	}
	return &Session{sdk: raw, config: c}, nil
}

// WithMiddleware returns a session copy with default middleware for adapters
// that do not supply their own operation decorator.
func (s *Session) WithMiddleware(wrap Middleware) *Session {
	clone := *s
	clone.wrap = wrap
	return &clone
}

// Raw returns the SDK configuration for advanced callers. Copy the value before modifying its settings.
func (s *Session) Raw() aws.Config { return s.sdk.Copy() }

// Region is the resolved region.
func (s *Session) Region() string { return s.sdk.Region }

// Endpoint is the explicit override, if any.
func (s *Session) Endpoint() string { return s.config.Endpoint }

// Timeout is the configured request budget.
func (s *Session) Timeout() time.Duration { return s.config.Timeout }

// OperationError wraps an original cause while mapping known AWS errors to simple sentinels.
func OperationError(operation, name, region string, cause error) error {
	if cause == nil {
		return nil
	}
	reason := classify(cause)
	message := operation
	if name != "" {
		message += fmt.Sprintf(" %q", name)
	}
	if region != "" {
		message += " in " + region
	}
	if reason == nil {
		message += ": AWS request failed"
	} else {
		message += ": " + reason.Error()
	}
	return &operationError{message: message, reason: reason, cause: cause}
}

type operationError struct {
	message string
	reason  error
	cause   error
}

func (e *operationError) Error() string        { return e.message }
func (e *operationError) Unwrap() error        { return e.cause }
func (e *operationError) Is(target error) bool { return target == e.reason }

func classify(cause error) error {
	if errors.Is(cause, context.DeadlineExceeded) {
		return ErrTimeout
	}
	for _, sentinel := range []error{ErrNotFound, ErrAlreadyExists, ErrAccessDenied, ErrThrottled, ErrInvalidInput, ErrTimeout} {
		if errors.Is(cause, sentinel) {
			return sentinel
		}
	}
	if errors.Is(cause, context.Canceled) {
		return context.Canceled
	}
	var api smithy.APIError
	if !errors.As(cause, &api) {
		return nil
	}
	switch api.ErrorCode() {
	case "QueueDoesNotExist", "NonExistentQueue", "AWS.SimpleQueueService.NonExistentQueue", "NotFound", "NotFoundException", "ResourceNotFoundException", "ParameterNotFound", "NoSuchBucket", "NoSuchKey", "UserNotFoundException":
		return ErrNotFound
	case "QueueNameExists", "ResourceAlreadyExistsException", "ParameterAlreadyExists", "BucketAlreadyExists", "BucketAlreadyOwnedByYou", "UsernameExistsException":
		return ErrAlreadyExists
	case "AccessDenied", "AccessDeniedException", "UnauthorizedOperation", "InvalidSecurity", "UnrecognizedClientException", "NotAuthorizedException":
		return ErrAccessDenied
	case "Throttling", "ThrottlingException", "RequestThrottled", "TooManyRequestsException", "ProvisionedThroughputExceededException", "SlowDown":
		return ErrThrottled
	case "InvalidParameterValue", "InvalidParameter", "InvalidParameterException", "InvalidMessageContents", "MissingParameter", "InvalidAddress", "ValidationException", "InvalidPasswordException", "CodeMismatchException", "ExpiredCodeException":
		return ErrInvalidInput
	case "RequestTimeout", "RequestTimeoutException":
		return ErrTimeout
	}
	return nil
}
