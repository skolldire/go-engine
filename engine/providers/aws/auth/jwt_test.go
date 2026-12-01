package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/skolldire/go-engine/auth/jwt"
	"github.com/skolldire/go-engine/aws/core"
)

type jwtFixture struct{ use string }

func (f jwtFixture) Verify(context.Context, string) (jwt.Claims, error) {
	return jwt.Claims{Subject: "42", Custom: map[string]any{"token_use": f.use}}, nil
}

func TestTokenUse(t *testing.T) {
	v := JWTVerifier{inner: jwtFixture{use: "id"}, tokenUse: "access"}
	if _, err := v.ValidateToken(t.Context(), "token"); !errors.Is(err, core.ErrAccessDenied) {
		t.Fatal(err)
	}
	v.inner = jwtFixture{use: "access"}
	if claims, err := v.ValidateToken(t.Context(), "token"); err != nil || claims.Subject != "42" {
		t.Fatal(claims, err)
	}
}
