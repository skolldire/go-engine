package main

import "github.com/skolldire/go-engine/engine/providers/aws/elasticache"

func main() {
	if err := elasticache.DefaultConfig().Validate(); err != nil {
		panic(err)
	}
}
