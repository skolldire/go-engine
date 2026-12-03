package secrets_test

import (
	"context"
	"fmt"

	"github.com/skolldire/go-engine/aws/secrets"
	"github.com/skolldire/go-engine/aws/secrets/secretstest"
)

func checkExample(err error) {
	if err != nil {
		panic(err)
	}
}

func ExampleClient_Get() {
	ctx := context.Background()
	s := secretstest.New(map[string]string{"order": "42"})
	out, err := s.Get(ctx, "order")
	checkExample(err)
	fmt.Println(out)
	// Output: 42
}

func ExampleGetJSON() {
	ctx := context.Background()
	s := secretstest.New(map[string]string{"order": "42"})
	out, err := secrets.GetJSON[int](ctx, s, "order")
	checkExample(err)
	fmt.Println(out)
	// Output: 42
}
