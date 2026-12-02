package main

import "github.com/skolldire/go-engine/engine/providers/aws/comprehend"

func main() {
	if err := comprehend.DefaultConfig().Validate(); err != nil {
		panic(err)
	}
}
