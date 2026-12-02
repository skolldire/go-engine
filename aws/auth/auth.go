// Package auth exposes Cognito user authentication through Go values.
package auth

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
	"github.com/skolldire/go-engine/aws/core"
)

// Config selects named user pool and public app client resources.
type Config struct {
	Pool string `json:"pool" mapstructure:"pool"`
	App  string `json:"app" mapstructure:"app"`
}

// ConfigError reports rejected settings.
type ConfigError = core.ConfigError

// DefaultConfig leaves required names for the application.
func DefaultConfig() Config { return Config{} }

// Validate checks the configured names.
func (c Config) Validate() error {
	if !valid(c.Pool, 128) || !valid(c.App, 128) {
		return &ConfigError{Field: "Config", Reason: "pool and app client names are required"}
	}
	return nil
}

// Tokens contains opaque response tokens and their lifetime.
type Tokens struct {
	Access   string
	ID       string
	Refresh  string
	Lifetime time.Duration
}

// Challenge carries the data needed to respond to a second factor.
type Challenge struct {
	Kind     string
	Session  string
	Username string
}

// Result holds either authorized tokens or a challenge.
type Result struct {
	Tokens    *Tokens
	Challenge *Challenge
}

// Claims holds identity returned by a trusted verifier.
type Claims struct {
	Subject  string
	Issuer   string
	Audience []string
	Groups   []string
	Expiry   time.Time
}

// TokenVerifier verifies signature, issuer, audience and token usage.
type TokenVerifier interface {
	ValidateToken(context.Context, string) (Claims, error)
}

// Dependencies supplies the application's verification and transport policies.
type Dependencies struct {
	Verifier TokenVerifier
	Wrap     core.Middleware
}

// Authenticator is the application authentication port.
type Authenticator interface {
	SignUp(context.Context, string, string, map[string]string) (string, error)
	ConfirmSignUp(context.Context, string, string) error
	SignIn(context.Context, string, string) (Result, error)
	Refresh(context.Context, string) (Tokens, error)
	RespondMFA(context.Context, Challenge, string) (Result, error)
	BeginMFA(context.Context, Challenge) (Enrollment, error)
	FinishMFA(context.Context, Challenge, Enrollment, string) (Result, error)
	ValidateToken(context.Context, string) (Claims, error)
}

// Client implements authentication against one named Cognito app.
type Client struct {
	session *core.Session
	native  *sdk.Client
	deps    Dependencies
	cfg     Config
	mu      sync.Mutex
	id      string
}

// New constructs a client. Resource names are resolved on first use.
func New(session *core.Session, cfg Config, deps Dependencies) (*Client, error) {
	if session == nil || session.Timeout() <= 0 {
		return nil, &ConfigError{Field: "Session", Reason: "a loaded session is required"}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Client{session: session, native: sdk.NewFromConfig(session.Raw()), deps: deps, cfg: cfg}, nil
}

// Raw returns the SDK client for advanced operations.
func (c *Client) Raw() *sdk.Client { return c.native }

func valid(value string, limit int) bool {
	return strings.TrimSpace(value) != "" && len(value) <= limit && !strings.ContainsAny(value, "\x00\r\n")
}

func (c *Client) resolve(ctx context.Context) (string, error) {
	c.mu.Lock()
	id := c.id
	c.mu.Unlock()
	if id != "" {
		return id, nil
	}
	pool, err := c.poolID(ctx)
	if err != nil {
		return "", err
	}
	var next *string
	for {
		page, err := core.CallRead(ctx, c.session, c.deps.Wrap, "list app clients", c.cfg.Pool, func(ctx context.Context) (*sdk.ListUserPoolClientsOutput, error) {
			return c.native.ListUserPoolClients(ctx, &sdk.ListUserPoolClientsInput{UserPoolId: aws.String(pool), MaxResults: aws.Int32(60), NextToken: next})
		})
		if err != nil {
			return "", err
		}
		for _, app := range page.UserPoolClients {
			if aws.ToString(app.ClientName) == c.cfg.App {
				id := aws.ToString(app.ClientId)
				c.mu.Lock()
				c.id = id
				c.mu.Unlock()
				return id, nil
			}
		}
		if page.NextToken == nil || aws.ToString(next) == aws.ToString(page.NextToken) {
			return "", core.OperationError("resolve app client", c.cfg.App, c.session.Region(), core.ErrNotFound)
		}
		next = page.NextToken
	}
}

func (c *Client) poolID(ctx context.Context) (string, error) {
	var next *string
	for {
		page, err := core.CallRead(ctx, c.session, c.deps.Wrap, "list user pools", c.cfg.Pool, func(ctx context.Context) (*sdk.ListUserPoolsOutput, error) {
			return c.native.ListUserPools(ctx, &sdk.ListUserPoolsInput{MaxResults: aws.Int32(60), NextToken: next})
		})
		if err != nil {
			return "", err
		}
		for _, pool := range page.UserPools {
			if aws.ToString(pool.Name) == c.cfg.Pool {
				return aws.ToString(pool.Id), nil
			}
		}
		if page.NextToken == nil || aws.ToString(next) == aws.ToString(page.NextToken) {
			return "", core.OperationError("resolve user pool", c.cfg.Pool, c.session.Region(), core.ErrNotFound)
		}
		next = page.NextToken
	}
}

// SignUp creates a new user and returns its subject.
func (c *Client) SignUp(ctx context.Context, username, password string, attributes map[string]string) (string, error) {
	if !valid(username, 128) || !valid(password, 256) || len(attributes) > 32 {
		return "", &ConfigError{Field: "Credentials", Reason: "invalid username, password or attribute count"}
	}
	attrs := make([]types.AttributeType, 0, len(attributes))
	for _, name := range slices.Sorted(maps.Keys(attributes)) {
		if !valid(name, 128) || len(attributes[name]) > 2048 {
			return "", &ConfigError{Field: "Attributes", Reason: "invalid name or value size"}
		}
		attrs = append(attrs, types.AttributeType{Name: aws.String(name), Value: aws.String(attributes[name])})
	}
	id, err := c.resolve(ctx)
	if err != nil {
		return "", err
	}
	return core.Call(ctx, c.session, c.deps.Wrap, "sign up", c.cfg.App, func(ctx context.Context) (string, error) {
		out, err := c.native.SignUp(ctx, &sdk.SignUpInput{ClientId: aws.String(id), Username: aws.String(username), Password: aws.String(password), UserAttributes: attrs})
		if err != nil {
			return "", err
		}
		return aws.ToString(out.UserSub), nil
	})
}

// ConfirmSignUp verifies the confirmation code sent during registration.
func (c *Client) ConfirmSignUp(ctx context.Context, username, code string) error {
	if !valid(username, 128) || !valid(code, 32) {
		return &ConfigError{Field: "Confirmation", Reason: "username and code are required"}
	}
	id, err := c.resolve(ctx)
	if err != nil {
		return err
	}
	_, err = core.Call(ctx, c.session, c.deps.Wrap, "confirm sign up", c.cfg.App, func(ctx context.Context) (*sdk.ConfirmSignUpOutput, error) {
		return c.native.ConfirmSignUp(ctx, &sdk.ConfirmSignUpInput{ClientId: aws.String(id), Username: aws.String(username), ConfirmationCode: aws.String(code)})
	})
	return err
}

// SignIn starts username and password authentication.
func (c *Client) SignIn(ctx context.Context, username, password string) (Result, error) {
	if !valid(username, 128) || !valid(password, 256) {
		return Result{}, &ConfigError{Field: "Credentials", Reason: "username and password are required"}
	}
	id, err := c.resolve(ctx)
	if err != nil {
		return Result{}, err
	}
	return core.Call(ctx, c.session, c.deps.Wrap, "sign in", c.cfg.App, func(ctx context.Context) (Result, error) {
		out, err := c.native.InitiateAuth(ctx, &sdk.InitiateAuthInput{ClientId: aws.String(id), AuthFlow: types.AuthFlowTypeUserPasswordAuth,
			AuthParameters: map[string]string{"USERNAME": username, "PASSWORD": password}})
		if err != nil {
			return Result{}, err
		}
		return result(out.AuthenticationResult, out.ChallengeName, out.Session, out.ChallengeParameters, username)
	})
}

// Refresh exchanges a refresh token for current tokens.
func (c *Client) Refresh(ctx context.Context, token string) (Tokens, error) {
	if !valid(token, 32<<10) {
		return Tokens{}, &ConfigError{Field: "RefreshToken", Reason: "is required and bounded"}
	}
	id, err := c.resolve(ctx)
	if err != nil {
		return Tokens{}, err
	}
	return core.Call(ctx, c.session, c.deps.Wrap, "refresh tokens", c.cfg.App, func(ctx context.Context) (Tokens, error) {
		out, err := c.native.GetTokensFromRefreshToken(ctx, &sdk.GetTokensFromRefreshTokenInput{ClientId: aws.String(id), RefreshToken: aws.String(token)})
		if err != nil {
			return Tokens{}, err
		}
		if out.AuthenticationResult == nil {
			return Tokens{}, errors.New("authentication response contained no tokens")
		}
		tokens := tokensFrom(out.AuthenticationResult)
		if tokens.Refresh == "" {
			tokens.Refresh = token
		}
		return tokens, nil
	})
}

// RespondMFA acknowledges a supported second-factor challenge.
func (c *Client) RespondMFA(ctx context.Context, challenge Challenge, code string) (Result, error) {
	var key string
	switch challenge.Kind {
	case "SOFTWARE_TOKEN_MFA":
		key = "SOFTWARE_TOKEN_MFA_CODE"
	case "SMS_MFA":
		key = "SMS_MFA_CODE"
	case "SMS_OTP":
		key = "SMS_OTP_CODE"
	case "EMAIL_OTP":
		key = "EMAIL_OTP_CODE"
	default:
		return Result{}, &ConfigError{Field: "Challenge", Reason: "unsupported MFA challenge"}
	}
	if !valid(challenge.Username, 128) || !valid(challenge.Session, 16<<10) || !valid(code, 32) {
		return Result{}, &ConfigError{Field: "Challenge", Reason: "username, session and verification code are required"}
	}
	id, err := c.resolve(ctx)
	if err != nil {
		return Result{}, err
	}
	return core.Call(ctx, c.session, c.deps.Wrap, "verify MFA", c.cfg.App, func(ctx context.Context) (Result, error) {
		out, err := c.native.RespondToAuthChallenge(ctx, &sdk.RespondToAuthChallengeInput{ClientId: aws.String(id),
			ChallengeName: types.ChallengeNameType(challenge.Kind), Session: aws.String(challenge.Session),
			ChallengeResponses: map[string]string{"USERNAME": challenge.Username, key: code}})
		if err != nil {
			return Result{}, err
		}
		return result(out.AuthenticationResult, out.ChallengeName, out.Session, out.ChallengeParameters, challenge.Username)
	})
}

// ValidateToken uses the application's trusted verifier.
func (c *Client) ValidateToken(ctx context.Context, token string) (Claims, error) {
	if ctx == nil || !valid(token, 32<<10) {
		return Claims{}, &ConfigError{Field: "Token", Reason: "requires context and a bounded token"}
	}
	if c.deps.Verifier == nil {
		return Claims{}, &ConfigError{Field: "Verifier", Reason: "is required for token validation"}
	}
	return c.deps.Verifier.ValidateToken(ctx, token)
}

func result(tokens *types.AuthenticationResultType, kind types.ChallengeNameType, session *string, params map[string]string, user string) (Result, error) {
	if tokens != nil {
		value := tokensFrom(tokens)
		return Result{Tokens: &value}, nil
	}
	if kind == "" || aws.ToString(session) == "" {
		return Result{}, errors.New("authentication response contained neither tokens nor a challenge")
	}
	if resolved := params["USERNAME"]; resolved != "" {
		user = resolved
	}
	return Result{Challenge: &Challenge{Kind: string(kind), Session: *session, Username: user}}, nil
}

func tokensFrom(tokens *types.AuthenticationResultType) Tokens {
	return Tokens{Access: aws.ToString(tokens.AccessToken), ID: aws.ToString(tokens.IdToken), Refresh: aws.ToString(tokens.RefreshToken),
		Lifetime: time.Duration(tokens.ExpiresIn) * time.Second}
}
