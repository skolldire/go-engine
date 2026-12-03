package main

import (
	"fmt"

	"github.com/skolldire/go-engine/outbox"
)

func main() {
	cfg := outbox.DefaultConfig()
	fmt.Printf("%+v\n", cfg)
}
