package main

import (
	"context"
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
	fmt.Println(id)
}
