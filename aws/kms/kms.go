// Package kms encrypts small values with a named symmetric AWS KMS key.
package kms

import (
	"context"
	"errors"
	"fmt"
	"regexp"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/kms"
	"github.com/aws/aws-sdk-go-v2/service/kms/types"
	"github.com/skolldire/go-engine/aws/core"
)

// ErrInvalidCiphertext indicates that the data, encryption context or key did
// not match the original encryption operation.
var ErrInvalidCiphertext = errors.New("aws/kms: invalid ciphertext, key or encryption context")

// ConfigError describes invalid client settings or operation input.
type ConfigError = core.ConfigError

// MaxPlaintextBytes is the maximum direct symmetric KMS encryption input.
const MaxPlaintextBytes = 4096

const maxCiphertextBytes = 6144

// Config selects a symmetric key by its full alias, for example alias/order-notes.
type Config struct {
	Alias string `mapstructure:"alias"`
}

// DefaultConfig leaves the key alias for the caller to select.
func DefaultConfig() Config { return Config{} }

var keyAlias = regexp.MustCompile(`^alias/[A-Za-z0-9/_-]{1,250}$`)

// Validate checks the key alias.
func (cfg Config) Validate() error {
	if !keyAlias.MatchString(cfg.Alias) {
		return &ConfigError{Field: "alias", Reason: "must be a KMS alias starting with alias/"}
	}
	return nil
}

// Client operates on a single key alias in the AWS session's account and region.
type Client struct {
	session *core.Session
	native  *sdk.Client
	alias   string
}

// New configures the client without contacting AWS.
func New(session *core.Session, cfg Config) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if session == nil {
		return nil, &ConfigError{Field: "session", Reason: "is required"}
	}
	return &Client{session: session, native: sdk.NewFromConfig(session.Raw()), alias: cfg.Alias}, nil
}

// Raw exposes the SDK client for administrative operations.
func (c *Client) Raw() *sdk.Client { return c.native }

// Encrypt returns an opaque ciphertext for a small value. Context entries
// should contain non-secret identifiers and must match at decryption.
func (c *Client) Encrypt(ctx context.Context, plaintext []byte, encryptionContext map[string]string) ([]byte, error) {
	if len(plaintext) == 0 || len(plaintext) > MaxPlaintextBytes {
		return nil, &ConfigError{Field: "plaintext", Reason: "must contain 1 to 4096 bytes"}
	}
	result, err := core.Call(ctx, c.session, nil, "encrypt", c.alias, func(ctx context.Context) (*sdk.EncryptOutput, error) {
		return c.native.Encrypt(ctx, &sdk.EncryptInput{KeyId: aws.String(c.alias), Plaintext: plaintext, EncryptionContext: encryptionContext})
	})
	if err != nil {
		return nil, err
	}
	return result.CiphertextBlob, nil
}

// Decrypt opens a ciphertext with the selected key and exact encryption context.
func (c *Client) Decrypt(ctx context.Context, ciphertext []byte, encryptionContext map[string]string) ([]byte, error) {
	if len(ciphertext) == 0 || len(ciphertext) > maxCiphertextBytes {
		return nil, &ConfigError{Field: "ciphertext", Reason: "must contain 1 to 6144 bytes"}
	}
	result, err := core.Call(ctx, c.session, nil, "decrypt", c.alias, func(ctx context.Context) (*sdk.DecryptOutput, error) {
		return c.native.Decrypt(ctx, &sdk.DecryptInput{KeyId: aws.String(c.alias), CiphertextBlob: ciphertext, EncryptionContext: encryptionContext})
	})
	if err != nil {
		var invalid *types.InvalidCiphertextException
		var wrongKey *types.IncorrectKeyException
		if errors.As(err, &invalid) || errors.As(err, &wrongKey) {
			return nil, fmt.Errorf("%w: %w", ErrInvalidCiphertext, err)
		}
		return nil, err
	}
	return result.Plaintext, nil
}
