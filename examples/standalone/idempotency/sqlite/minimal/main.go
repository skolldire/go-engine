package main

import (
	"log"

	"github.com/skolldire/go-engine/idempotency/sqlite"
)

func main() {
	if err := sqlite.DefaultConfig().Validate(); err != nil {
		log.Fatal(err)
	}
}
