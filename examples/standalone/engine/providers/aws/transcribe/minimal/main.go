package main

import "github.com/skolldire/go-engine/engine/providers/aws/transcribe"

func main() {
	if err := transcribe.DefaultConfig().Validate(); err != nil {
		panic(err)
	}
}
