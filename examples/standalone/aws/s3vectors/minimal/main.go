package main

import "github.com/skolldire/go-engine/aws/s3vectors"

func main() {
	cfg := s3vectors.Config{Bucket: "support-vectors", Index: "cases", Dimension: 3}
	if err := cfg.Validate(); err != nil {
		panic(err)
	}
}
