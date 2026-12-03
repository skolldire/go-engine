package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/skolldire/go-engine/aws/queue"
	"github.com/skolldire/go-engine/aws/queue/queuetest"
)

func main() {
	port := queuetest.New()
	id, err := queue.SendJSON(context.Background(), port, struct{ Item string }{"book"}, nil)
	if err != nil {
		panic(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	err = queue.ConsumeJSON(ctx, port, func(_ context.Context, msg queue.Message[struct{ Item string }]) error {
		fmt.Println(id, msg.Body.Item)
		stop()
		return nil
	}, queue.DefaultConsumeOptions())
	if !errors.Is(err, context.Canceled) {
		panic(err)
	}
}
