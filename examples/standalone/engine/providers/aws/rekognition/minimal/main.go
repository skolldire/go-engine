package main

import "github.com/skolldire/go-engine/engine/providers/aws/rekognition"

func main() {
	if err := rekognition.DefaultConfig().Validate(); err != nil {
		panic(err)
	}
}
