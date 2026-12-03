package function_test

import (
	"context"
	"fmt"

	"github.com/skolldire/go-engine/aws/function"
	"github.com/skolldire/go-engine/aws/function/functiontest"
)

func checkExample(err error) {
	if err != nil {
		panic(err)
	}
}

func ExampleInvoke() {
	ctx := context.Background()
	p := functiontest.New(map[string]functiontest.Handler{"echo": func(_ context.Context, b []byte) ([]byte, error) { return b, nil }})
	answer, err := function.Invoke[int, int](ctx, p, "echo", 42)
	checkExample(err)
	fmt.Println(answer)
	// Output: 42
}
