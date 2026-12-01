package auth_test

import (
	"context"
	"fmt"

	"github.com/skolldire/go-engine/aws/auth"
	"github.com/skolldire/go-engine/aws/auth/authtest"
)

func checkExample(err error) {
	if err != nil {
		panic(err)
	}
}
func registered(ctx context.Context) auth.Authenticator {
	a := authtest.New()
	_, err := a.SignUp(ctx, "buyer", "test-password", nil)
	checkExample(err)
	checkExample(a.ConfirmSignUp(ctx, "buyer", "123456"))
	return a
}
func authenticated(ctx context.Context, a auth.Authenticator) auth.Tokens {
	result, err := a.SignIn(ctx, "buyer", "test-password")
	checkExample(err)
	return *result.Tokens
}

func ExampleClient_SignUp() {
	ctx := context.Background()
	a := authtest.New()
	subject, err := a.SignUp(ctx, "buyer", "test-password", nil)
	checkExample(err)
	fmt.Println(subject)
	// Output: buyer
}

func ExampleClient_ConfirmSignUp() {
	ctx := context.Background()
	a := authtest.New()
	_, err := a.SignUp(ctx, "buyer", "test-password", nil)
	checkExample(err)
	fmt.Println(a.ConfirmSignUp(ctx, "buyer", "123456") == nil)
	// Output: true
}

func ExampleClient_SignIn() {
	ctx := context.Background()
	a := registered(ctx)
	result, err := a.SignIn(ctx, "buyer", "test-password")
	checkExample(err)
	fmt.Println(result.Tokens != nil)
	// Output: true
}

func ExampleClient_Refresh() {
	ctx := context.Background()
	a := registered(ctx)
	first := authenticated(ctx, a)
	next, err := a.Refresh(ctx, first.Refresh)
	checkExample(err)
	fmt.Println(next.Refresh != first.Refresh)
	// Output: true
}

func ExampleClient_RespondMFA() {
	ctx := context.Background()
	a := registered(ctx)
	r, err := a.RespondMFA(ctx, auth.Challenge{Kind: "SOFTWARE_TOKEN_MFA", Session: "test", Username: "buyer"}, "123456")
	checkExample(err)
	fmt.Println(r.Tokens != nil)
	// Output: true
}

func ExampleClient_BeginMFA() {
	ctx := context.Background()
	a := registered(ctx)
	e, err := a.BeginMFA(ctx, auth.Challenge{Kind: "MFA_SETUP", Session: "test", Username: "buyer"})
	checkExample(err)
	fmt.Println(e.Secret != "")
	// Output: true
}

func ExampleClient_FinishMFA() {
	ctx := context.Background()
	a := registered(ctx)
	ch := auth.Challenge{Kind: "MFA_SETUP", Session: "test", Username: "buyer"}
	enrollment, err := a.BeginMFA(ctx, ch)
	checkExample(err)
	r, err := a.FinishMFA(ctx, ch, enrollment, "123456")
	checkExample(err)
	fmt.Println(r.Tokens != nil)
	// Output: true
}

func ExampleClient_ValidateToken() {
	ctx := context.Background()
	a := registered(ctx)
	v, err := a.ValidateToken(ctx, authenticated(ctx, a).Access)
	checkExample(err)
	fmt.Println(v.Subject)
	// Output: buyer
}
