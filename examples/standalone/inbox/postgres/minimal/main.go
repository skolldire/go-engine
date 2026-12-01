package main

import (
	"fmt"

	"github.com/skolldire/go-engine/inbox/postgres"
)

func main() {
	cfg := postgres.DefaultConfig()
	fmt.Printf("%+v\n", cfg)
}
