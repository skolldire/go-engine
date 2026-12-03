package main

import (
	"context"
	"fmt"

	"github.com/skolldire/go-engine/cache"
	"github.com/skolldire/go-engine/cache/cachetest"
)

type catalog struct {
	cache *cache.Cache[string]
	find  func(context.Context, string) (string, error)
}

func (c catalog) title(ctx context.Context, sku string) (string, error) {
	return c.cache.GetOrLoad(ctx, sku, func(ctx context.Context) (string, error) {
		return c.find(ctx, sku)
	})
}

func main() {
	cached, err := cache.New(cache.DefaultConfig(), cache.Dependencies[string]{Store: cachetest.New[string]()})
	if err != nil {
		panic(err)
	}
	products := catalog{cache: cached, find: func(_ context.Context, sku string) (string, error) {
		return "Product " + sku, nil
	}}
	title, err := products.title(context.Background(), "42")
	if err != nil {
		panic(err)
	}
	fmt.Println(title)
}
