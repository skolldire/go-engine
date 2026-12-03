package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/skolldire/go-engine/engine"
)

func run() error {
	var stack engine.Stack
	if err := stack.Defer("output", func(context.Context) error {
		_, err := fmt.Println("resource closed")
		return err
	}); err != nil {
		return err
	}
	shutdown, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	return stack.Close(shutdown)
}

func main() {
	if err := run(); err != nil {
		slog.Error("stop example", "error", err)
		os.Exit(1)
	}
}
