package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/s3vectors"
	"github.com/aws/aws-sdk-go-v2/service/s3vectors/types"
	"github.com/skolldire/go-engine/aws/core"
)

func TestAWSEmulatorRAGSources(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		t.Skip("requires AWS Emulator")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	cfg := load(ctx)
	cfg.AWS.Endpoint, cfg.Store, cfg.Bucket, cfg.Index = endpoint, "s3", fmt.Sprintf("rag-%d", time.Now().UnixNano()), "policies"
	session, err := core.Load(ctx, cfg.AWS)
	if err != nil {
		t.Fatal(err)
	}
	vectors := sdk.NewFromConfig(session.Raw())
	if _, err := vectors.CreateVectorBucket(ctx, &sdk.CreateVectorBucketInput{VectorBucketName: &cfg.Bucket}); err != nil {
		t.Fatal(err)
	}
	if _, err := vectors.CreateIndex(ctx, &sdk.CreateIndexInput{
		VectorBucketName: &cfg.Bucket, IndexName: &cfg.Index, Dimension: aws.Int32(2), DataType: types.DataTypeFloat32, DistanceMetric: types.DistanceMetricCosine,
	}); err != nil {
		t.Fatal(err)
	}
	out := run(ctx, cfg)
	if out.Source != "returns" || out.Answer != "The return window is 30 days." {
		t.Fatal(out)
	}
}

func TestOllamaPGVectorRAG(t *testing.T) {
	dsn, endpoint := os.Getenv("RAG_POSTGRES_DSN"), os.Getenv("GO_ENGINE_TEST_OLLAMA_URL")
	if dsn == "" && endpoint == "" {
		t.Skip("requires RAG_POSTGRES_DSN and GO_ENGINE_TEST_OLLAMA_URL")
	}
	if dsn == "" || endpoint == "" {
		t.Fatal("set both RAG_POSTGRES_DSN and GO_ENGINE_TEST_OLLAMA_URL")
	}
	t.Setenv("OPENAI_API_KEY", "")
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	endpoint = strings.TrimRight(endpoint, "/")
	cfg := settings{
		Backend: "openai", Store: "pgvector", Dimension: 384, Table: "embeddings",
		Model: "qwen2.5:0.5b", Endpoint: endpoint + "/v1/chat/completions",
		EmbeddingModel: "all-minilm", EmbeddingEndpoint: endpoint + "/v1/embeddings",
	}
	out := run(ctx, cfg)
	if out.Source != "returns" || !strings.Contains(strings.ToLower(out.Answer), "30 days") {
		t.Fatalf("want 30 days cited from returns, got %#v", out)
	}
}
