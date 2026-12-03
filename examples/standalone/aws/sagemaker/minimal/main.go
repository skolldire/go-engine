package main

import "github.com/skolldire/go-engine/aws/sagemaker"

func main() {
	cfg := sagemaker.DefaultConfig()
	cfg.EndpointName = "support-escalation"
	if err := cfg.Validate(); err != nil {
		panic(err)
	}
}
