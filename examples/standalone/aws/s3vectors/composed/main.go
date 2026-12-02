package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/s3vectors"
)

type Case struct {
	Category string `json:"category"`
}

func main() {
	bucket := os.Getenv("VECTOR_BUCKET")
	if bucket == "" {
		return
	}
	ctx := context.Background()
	session, err := core.Load(ctx, core.DefaultConfig())
	if err != nil {
		slog.Error("S3 Vectors example failed", "error", err)
		os.Exit(1)
	}
	client, err := s3vectors.New[Case](session, s3vectors.Config{Bucket: bucket, Index: "cases", Dimension: 3}, s3vectors.Dependencies{})
	if err != nil {
		slog.Error("S3 Vectors example failed", "error", err)
		os.Exit(1)
	}
	if err := client.Put(ctx, s3vectors.Vector[Case]{Key: "sample", Values: []float32{1, 0, 0}, Metadata: Case{Category: "billing"}}); err != nil {
		slog.Error("S3 Vectors example failed", "error", err)
		os.Exit(1)
	}
	hits, err := client.Query(ctx, s3vectors.Query{Values: []float32{0.9, 0, 0}, TopK: 1, Equals: map[string]string{"category": "billing"}})
	if err != nil {
		slog.Error("S3 Vectors example failed", "error", err)
		os.Exit(1)
	}
	slog.Info("Found support cases", "count", len(hits))
}
