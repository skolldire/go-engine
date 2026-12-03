package main

import "github.com/skolldire/go-engine/aws/rekognition"

func main() {
	cfg := rekognition.DefaultConfig()
	cfg.Bucket = "assembled-app-images"
	if err := cfg.Validate(); err != nil {
		panic(err)
	}
}
