package main

import "github.com/skolldire/go-engine/engine/providers/aws/bedrock"

func main() {
	if err := bedrock.DefaultConfig().Validate(); err != nil {
		panic(err)
	}
}
