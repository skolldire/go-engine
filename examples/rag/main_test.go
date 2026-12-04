package main

import (
	"context"
	"fmt"
	"os"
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
