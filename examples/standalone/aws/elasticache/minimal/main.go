package main

import "github.com/skolldire/go-engine/aws/elasticache"

func main() {
	cfg := elasticache.Config{CacheName: "orders-cache", Username: "app-user"}
	if err := cfg.Validate(); err != nil {
		panic(err)
	}
}
