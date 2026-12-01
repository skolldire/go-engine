package main

import (
	"context"
	"fmt"

	"github.com/skolldire/go-engine/validation"
)

type emailRequired struct{}

func (emailRequired) Struct(_ context.Context, value any) error {
	input, ok := value.(signup)
	if !ok {
		return validation.ErrInvalidCall
	}
	if input.Email == "" {
		return validation.Errors{{Path: "email", Rule: "required"}}
	}
	return nil
}

type signup struct{ Email string }

func register(ctx context.Context, validator validation.Validator, input signup) error {
	return validator.Struct(ctx, input)
}

func main() {
	fmt.Println(register(context.Background(), emailRequired{}, signup{}))
}
