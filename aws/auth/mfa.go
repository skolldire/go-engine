package auth

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
	"github.com/skolldire/go-engine/aws/core"
)

// Enrollment contains the TOTP secret and opaque enrollment session.
type Enrollment struct {
	Secret  string
	Session string
}

// BeginMFA enrolls a software authenticator during an MFA_SETUP challenge.
func (c *Client) BeginMFA(ctx context.Context, challenge Challenge) (Enrollment, error) {
	if challenge.Kind != "MFA_SETUP" || !valid(challenge.Session, 16<<10) {
		return Enrollment{}, &ConfigError{Field: "Challenge", Reason: "requires an MFA setup session"}
	}
	return core.Call(ctx, c.session, c.deps.Wrap, "begin MFA enrollment", c.cfg.App, func(ctx context.Context) (Enrollment, error) {
		out, err := c.native.AssociateSoftwareToken(ctx, &sdk.AssociateSoftwareTokenInput{Session: aws.String(challenge.Session)})
		if err != nil {
			return Enrollment{}, err
		}
		return Enrollment{Secret: aws.ToString(out.SecretCode), Session: aws.ToString(out.Session)}, nil
	})
}

// FinishMFA verifies enrollment and completes the sign-in challenge.
func (c *Client) FinishMFA(ctx context.Context, challenge Challenge, enrollment Enrollment, code string) (Result, error) {
	if challenge.Kind != "MFA_SETUP" || !valid(challenge.Username, 128) || !valid(enrollment.Session, 16<<10) || !valid(code, 32) {
		return Result{}, &ConfigError{Field: "Enrollment", Reason: "requires a username, enrollment session and verification code"}
	}
	id, err := c.resolve(ctx)
	if err != nil {
		return Result{}, err
	}
	verified, err := core.Call(ctx, c.session, c.deps.Wrap, "verify MFA enrollment", c.cfg.App, func(ctx context.Context) (string, error) {
		out, err := c.native.VerifySoftwareToken(ctx, &sdk.VerifySoftwareTokenInput{Session: aws.String(enrollment.Session), UserCode: aws.String(code)})
		if err != nil {
			return "", err
		}
		if out.Status != types.VerifySoftwareTokenResponseTypeSuccess || aws.ToString(out.Session) == "" {
			return "", core.ErrAccessDenied
		}
		return *out.Session, nil
	})
	if err != nil {
		return Result{}, err
	}
	return core.Call(ctx, c.session, c.deps.Wrap, "finish MFA enrollment", c.cfg.App, func(ctx context.Context) (Result, error) {
		out, err := c.native.RespondToAuthChallenge(ctx, &sdk.RespondToAuthChallengeInput{
			ChallengeName: types.ChallengeNameTypeMfaSetup, ClientId: aws.String(id), Session: aws.String(verified),
			ChallengeResponses: map[string]string{"USERNAME": challenge.Username},
		})
		if err != nil {
			return Result{}, err
		}
		return result(out.AuthenticationResult, out.ChallengeName, out.Session, out.ChallengeParameters, challenge.Username)
	})
}
