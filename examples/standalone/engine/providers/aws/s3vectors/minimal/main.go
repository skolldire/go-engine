package main

import "github.com/skolldire/go-engine/engine/providers/aws/s3vectors"

func main() {
	if err := s3vectors.DefaultConfig().Validate(); err != nil {
		panic(err)
	}
}
