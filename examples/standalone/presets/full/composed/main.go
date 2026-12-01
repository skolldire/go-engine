package main

import (
	"fmt"

	"github.com/skolldire/go-engine/presets/full"
)

func main() {
	cfg := full.DefaultConfig()
	cfg.HTTP.Router.AllowedHosts = []string{"localhost"}
	cfg.HTTP.Server.Listen = "127.0.0.1:0"
	cfg.HTTP.EnableOperations = false
	if err := cfg.Validate(); err != nil {
		panic(err)
	}
	fmt.Println("preset configuration valid")
}
