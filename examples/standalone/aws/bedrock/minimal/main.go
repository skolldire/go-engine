package main

import "github.com/skolldire/go-engine/aws/bedrock"

func main() {
	cfg := bedrock.DefaultConfig()
	cfg.ModelID = "amazon.nova-lite-v1:0"
	if err := cfg.Validate(); err != nil {
		panic(err)
	}
}
