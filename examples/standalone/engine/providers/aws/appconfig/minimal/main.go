package main

import (
	"log"

	"github.com/skolldire/go-engine/engine/providers/aws/appconfig"
)

func main() {
	cfg := appconfig.DefaultConfig()
	if err := cfg.Validate(); err != nil {
		log.Fatal(err)
	}
}
