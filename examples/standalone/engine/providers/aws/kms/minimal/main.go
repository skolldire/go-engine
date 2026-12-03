package main

import "github.com/skolldire/go-engine/engine/providers/aws/kms"

func main() {
	if err := kms.DefaultConfig().Validate(); err != nil {
		panic(err)
	}
}
