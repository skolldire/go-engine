package main

import (
	"context"
	"fmt"

	"github.com/skolldire/go-engine/aws/auth/authtest"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	ctx := context.Background()
	port := authtest.New()
	_, err := port.SignUp(ctx, "buyer", "test-password", nil)
	check(err)
	check(port.ConfirmSignUp(ctx, "buyer", "123456"))
	result, err := port.SignIn(ctx, "buyer", "test-password")
	check(err)
	claims, err := port.ValidateToken(ctx, result.Tokens.Access)
	check(err)
	fmt.Println(claims.Subject)
}
