package main

import (
	"context"
	"fmt"

	"github.com/skolldire/go-engine/cache"
	"github.com/skolldire/go-engine/cache/cachetest"
)

func main() {
	service, err := cache.New(cache.DefaultConfig(), cache.Dependencies[string]{Store: cachetest.New[string]()})
	if err != nil {
		panic(err)
	}
	value, err := service.GetOrLoad(context.Background(), "order", func(context.Context) (string, error) {
		return "book", nil
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(value)
}
