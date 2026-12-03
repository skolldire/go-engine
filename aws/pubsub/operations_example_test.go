package pubsub_test

import (
	"context"
	"fmt"

	"github.com/skolldire/go-engine/aws/pubsub/pubsubtest"
)

func checkExample(err error) {
	if err != nil {
		panic(err)
	}
}

func ExampleClient_Publish() {
	ctx := context.Background()
	p := pubsubtest.New()
	id, err := p.Publish(ctx, "orders", 42, nil)
	checkExample(err)
	fmt.Println(id)
	// Output: 1
}

func ExampleClient_SMS() {
	ctx := context.Background()
	p := pubsubtest.New()
	id, err := p.SMS(ctx, "+12025550123", "Order ready")
	checkExample(err)
	fmt.Println(id)
	// Output: 1
}
