package main

import "github.com/skolldire/go-engine/aws/transcribe"

func main() {
	cfg := transcribe.Config{InputBucket: "support-recordings", OutputBucket: "support-transcripts"}
	if err := cfg.Validate(); err != nil {
		panic(err)
	}
}
