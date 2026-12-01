package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/skolldire/go-engine/config"
	adapter "github.com/skolldire/go-engine/database/memcached/native"
	"github.com/skolldire/go-engine/engine"
	provider "github.com/skolldire/go-engine/engine/providers/memcached"
)

type source struct{}

func (source) Load(context.Context) (config.Document, error) {
	return config.Document{"memcached": map[string]any{"instances": map[string]any{"configured": map[string]any{}}}}, nil
}

func main() {
	ctx := context.Background()
	snapshot, err := engine.Load(ctx, engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{source{}}})
	if err != nil {
		panic(err)
	}
	_, err = provider.Open(ctx, snapshot, provider.Config{Instance: "missing"}, adapter.Dependencies{})
	if !errors.Is(err, config.ErrSectionMissing) {
		panic(err)
	}
	fmt.Println(provider.ConfigKey)
}
