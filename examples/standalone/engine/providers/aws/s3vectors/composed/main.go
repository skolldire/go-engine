package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/skolldire/go-engine/aws/core"
	adapter "github.com/skolldire/go-engine/aws/s3vectors"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
	"github.com/skolldire/go-engine/engine/providers/aws/s3vectors"
)

type source config.Document

func (s source) Load(context.Context) (config.Document, error) { return config.Document(s), nil }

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
	doc := source{"aws": map[string]any{"s3vectors": map[string]any{"instances": map[string]any{
		"support-cases": map[string]any{"bucket": bucket, "index": "cases", "dimension": 3},
	}}}}
	snapshot, err := engine.Load(ctx, engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{doc}})
	if err != nil {
		slog.Error("S3 Vectors example failed", "error", err)
		os.Exit(1)
	}
	client, err := s3vectors.Open[Case](ctx, snapshot, session, s3vectors.Config{Instance: "support-cases"}, adapter.Dependencies{})
	if err != nil {
		slog.Error("S3 Vectors example failed", "error", err)
		os.Exit(1)
	}
	hits, err := client.Query(ctx, adapter.Query{Values: []float32{0.9, 0, 0}, TopK: 1})
	if err != nil {
		slog.Error("S3 Vectors example failed", "error", err)
		os.Exit(1)
	}
	slog.Info("Found support cases", "count", len(hits))
}
