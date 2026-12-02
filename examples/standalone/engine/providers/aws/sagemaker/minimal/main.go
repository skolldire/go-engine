package main

import "github.com/skolldire/go-engine/engine/providers/aws/sagemaker"

func main() {
	if err := sagemaker.DefaultConfig().Validate(); err != nil {
		panic(err)
	}
}
