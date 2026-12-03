package auth_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/skolldire/go-engine/aws/auth"
	"github.com/skolldire/go-engine/aws/auth/authtest"
	"github.com/skolldire/go-engine/aws/core"
)

func handle(err error) {
	if err != nil {
		panic(err)
	}
}

func Example() {
	ctx := context.Background()
	port := authtest.New()
	_, err := port.SignUp(ctx, "buyer", "test-password", nil)
	handle(err)
	handle(port.ConfirmSignUp(ctx, "buyer", "123456"))
	result, err := port.SignIn(ctx, "buyer", "test-password")
	handle(err)
	claims, err := port.ValidateToken(ctx, result.Tokens.Access)
	handle(err)
	fmt.Println(claims.Subject)
	// Output: buyer
}

func FuzzConfig(f *testing.F) {
	f.Add("orders")
	f.Add("")
	f.Fuzz(func(t *testing.T, value string) {
		cfg := auth.Config{Pool: "customers", App: "web"}
		cfg.Pool = value
		if err := cfg.Validate(); err != nil && !errors.Is(err, core.ErrInvalidInput) {
			t.Fatal(err)
		}
	})
}
