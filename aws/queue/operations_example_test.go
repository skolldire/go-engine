package queue_test

import (
	"context"
	"errors"
	"fmt"

	"github.com/skolldire/go-engine/aws/queue"
	"github.com/skolldire/go-engine/aws/queue/queuetest"
)

func checkExample(err error) {
	if err != nil {
		panic(err)
	}
}
func enqueue(ctx context.Context) *queuetest.Queue {
	q := queuetest.New()
	_, err := queue.SendJSON(ctx, q, 42, nil)
	checkExample(err)
	return q
}

func ExampleClient_Send() {
	ctx := context.Background()
	q := queuetest.New()
	id, err := q.Send(ctx, []byte("ready"), nil)
	checkExample(err)
	fmt.Println(id)
	// Output: 1
}

func ExampleSendJSON() {
	ctx := context.Background()
	q := queuetest.New()
	id, err := queue.SendJSON(ctx, q, 42, nil)
	checkExample(err)
	fmt.Println(id)
	// Output: 1
}

func ExampleClient_SendBatch() {
	ctx := context.Background()
	q := queuetest.New()
	results, err := q.SendBatch(ctx, []queue.Outgoing{{Body: []byte("one")}, {Body: []byte("two")}})
	checkExample(err)
	fmt.Println(len(results))
	// Output: 2
}

func ExampleClient_Consume() {
	ctx := context.Background()
	q := enqueue(ctx)
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	err := q.Consume(ctx, func(_ context.Context, m queue.Message[[]byte]) error {
		fmt.Println(string(m.Body))
		stop()
		return nil
	}, queue.DefaultConsumeOptions())
	if !errors.Is(err, context.Canceled) {
		panic(err)
	}
	// Output: 42
}

func ExampleConsumeJSON() {
	ctx := context.Background()
	q := enqueue(ctx)
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	err := queue.ConsumeJSON(ctx, q, func(_ context.Context, m queue.Message[int]) error { fmt.Println(m.Body); stop(); return nil }, queue.DefaultConsumeOptions())
	if !errors.Is(err, context.Canceled) {
		panic(err)
	}
	// Output: 42
}
