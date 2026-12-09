package secretsmanager

import (
	"context"
	"errors"
	"unicode/utf8"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/skolldire/go-engine/aws/core"
)

// ErrSecretConflict indicates that a secret name is already bound to a different value.
var ErrSecretConflict = errors.New("secret name is already bound to a different value")

var errSecretRequest = errors.New("request to Secrets Manager failed")

// CreateImmutable creates a named text secret and returns its name for Get.
// An existing name with the same current text succeeds. A different value
// returns ErrSecretConflict. Use a new name for each rotation.
func (c *Client) CreateImmutable(ctx context.Context, name, value, token string) (string, error) {
	if err := c.validateName(name); err != nil {
		return "", err
	}
	if len(value) == 0 || len(value) > 65536 || !utf8.ValidString(value) {
		return "", &ConfigError{Field: "SecretString", Reason: "requires 1 to 65536 bytes of valid UTF-8"}
	}
	if n := utf8.RuneCountInString(token); n < 32 || n > 64 || !utf8.ValidString(token) {
		return "", &ConfigError{Field: "ClientRequestToken", Reason: "requires 32 to 64 valid UTF-8 characters"}
	}
	return core.Call(ctx, c.session, c.wrap, "create immutable secret", "", func(ctx context.Context) (string, error) {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		// Suppress SDK wire logging for both requests containing secret material.
		quiet := func(o *sdk.Options) { o.ClientLogMode = 0 }
		_, err := c.native.CreateSecret(ctx, &sdk.CreateSecretInput{
			Name: aws.String(name), SecretString: aws.String(value), ClientRequestToken: aws.String(token),
		}, quiet)
		if err == nil {
			return name, nil
		}
		var api interface{ ErrorCode() string }
		if !errors.As(err, &api) || (api.ErrorCode() != "ResourceExistsException" && api.ErrorCode() != "ResourceAlreadyExistsException") {
			return "", redactSecretError(err)
		}
		current, err := c.native.GetSecretValue(ctx, &sdk.GetSecretValueInput{SecretId: aws.String(name)}, quiet)
		if err != nil {
			return "", redactSecretError(err)
		}
		if current.SecretString == nil || *current.SecretString != value {
			return "", ErrSecretConflict
		}
		return name, nil
	})
}

func redactSecretError(err error) error {
	safe := core.OperationError("Secrets Manager request", "", "", err)
	for _, kind := range []error{context.Canceled, context.DeadlineExceeded, core.ErrTimeout, core.ErrNotFound, core.ErrAccessDenied, core.ErrThrottled, core.ErrInvalidInput} {
		if errors.Is(safe, kind) {
			return kind
		}
	}
	return errSecretRequest
}
