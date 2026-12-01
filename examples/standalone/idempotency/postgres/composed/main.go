package main

import (
	"fmt"

	"github.com/skolldire/go-engine/idempotency/postgres"
)

func main() {
	cfg := postgres.DefaultConfig()
	fmt.Printf("%+v\n", cfg)
}
