package main

import (
	"fmt"
	"github.com/skolldire/go-engine/testkit/database/redis"
)

func main() {
	cfg := redis.DefaultConfig()
	if err := cfg.Validate(); err != nil {
		panic(err)
	}
	fmt.Println(cfg.Address)
}
