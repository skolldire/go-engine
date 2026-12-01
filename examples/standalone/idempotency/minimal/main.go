package main

import (
	"fmt"

	"github.com/skolldire/go-engine/idempotency"
)

func main() {
	cfg := idempotency.DefaultConfig()
	fmt.Printf("%+v\n", cfg)
}
