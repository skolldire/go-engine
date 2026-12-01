package main

import (
	"context"
	"fmt"

	"github.com/skolldire/go-engine/aws/function"
	"github.com/skolldire/go-engine/aws/function/functiontest"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	ctx := context.Background()
	port := functiontest.New(map[string]functiontest.Handler{"echo": func(_ context.Context, body []byte) ([]byte, error) { return body, nil }})
	got, err := function.Invoke[int, int](ctx, port, "echo", 42)
	check(err)
	fmt.Println(got)
}
