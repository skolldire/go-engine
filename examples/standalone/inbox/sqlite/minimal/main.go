package main

import (
	"log"

	"github.com/skolldire/go-engine/inbox/sqlite"
)

func main() {
	if err := sqlite.DefaultConfig().Validate(); err != nil {
		log.Fatal(err)
	}
}
