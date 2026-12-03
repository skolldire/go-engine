package auth

import (
	"context"
	"slices"

	"github.com/skolldire/go-engine/auth/jwt"
	adapter "github.com/skolldire/go-engine/aws/auth"
	"github.com/skolldire/go-engine/aws/core"
)

type verifiedJWT interface {
	Verify(context.Context, string) (jwt.Claims, error)
}

// JWTVerifier adapts the JWT module to the Cognito token verification port.
type JWTVerifier struct {
	inner    verifiedJWT
	tokenUse string
}

// NewJWTVerifier configures verification of Cognito access or ID tokens.
// Set Issuer, Audience and JWKSURL in cfg to the trusted Cognito app values.
func NewJWTVerifier(cfg jwt.Config, deps jwt.Dependencies, use string) (*JWTVerifier, error) {
	switch use {
	case "access":
		cfg.AudienceClaim = "client_id"
	case "id":
		cfg.AudienceClaim = "aud"
	default:
		return nil, &ConfigError{Field: "TokenUse", Reason: "must be access or id"}
	}
	cfg.GroupsClaim = "cognito:groups"
	cfg.Algorithms = []string{"RS256"}
	v, err := jwt.NewVerifier(cfg, deps)
	if err != nil {
		return nil, err
	}
	return &JWTVerifier{inner: v, tokenUse: use}, nil
}

// ValidateToken verifies a token and requires the selected Cognito token use.
func (v *JWTVerifier) ValidateToken(ctx context.Context, token string) (adapter.Claims, error) {
	out, err := v.inner.Verify(ctx, token)
	if err != nil {
		return adapter.Claims{}, err
	}
	if out.Custom["token_use"] != v.tokenUse || out.Subject == "" {
		return adapter.Claims{}, core.ErrAccessDenied
	}
	return adapter.Claims{Subject: out.Subject, Issuer: out.Issuer, Audience: slices.Clone(out.Audience),
		Groups: slices.Clone(out.Groups), Expiry: out.Expiry}, nil
}
