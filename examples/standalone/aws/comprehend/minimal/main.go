package main

import "github.com/skolldire/go-engine/aws/comprehend"

func main() {
	if err := comprehend.DefaultConfig().Validate(); err != nil {
		panic(err)
	}
}
