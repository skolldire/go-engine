package main

import (
	"context"
	"errors"
	"testing"
)

func TestUnwindOnConstructionFailure(t *testing.T) {
	ctx := t.Context()
	snapshot, err := load(ctx, appSettings)
	if err != nil {
		t.Fatal(err)
	}
	failed := errors.New("worker b could not start")
	var stopped string
	err = build(ctx, snapshot, func(_ context.Context, cfg workerConfig) (func(context.Context) error, error) {
		if cfg.Name == "b" {
			return nil, failed
		}
		return func(context.Context) error {
			stopped = cfg.Name
			return nil
		}, nil
	})
	if !errors.Is(err, failed) || stopped != "a" {
		t.Fatalf("stopped=%q err=%v", stopped, err)
	}
}
