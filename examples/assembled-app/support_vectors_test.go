package main

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/s3vectors"
	"github.com/aws/aws-sdk-go-v2/service/s3vectors/types"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/s3vectors"
)

const supportVectorIndex = "cases"

func provisionSupportVectors(t *testing.T, ctx context.Context, session *core.Session, bucket string, dimensions int32) {
	t.Helper()
	client := sdk.NewFromConfig(session.Raw())
	if _, err := client.CreateVectorBucket(ctx, &sdk.CreateVectorBucketInput{VectorBucketName: aws.String(bucket)}); err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := client.DeleteVectorBucket(ctx, &sdk.DeleteVectorBucketInput{VectorBucketName: aws.String(bucket)})
		return err
	})
	if _, err := client.CreateIndex(ctx, &sdk.CreateIndexInput{
		VectorBucketName: aws.String(bucket), IndexName: aws.String(supportVectorIndex),
		DataType: types.DataTypeFloat32, Dimension: aws.Int32(dimensions), DistanceMetric: types.DistanceMetricEuclidean,
	}); err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := client.DeleteIndex(ctx, &sdk.DeleteIndexInput{VectorBucketName: aws.String(bucket), IndexName: aws.String(supportVectorIndex)})
		return err
	})
}

func checkSupportVectors(t *testing.T, request func(method, path, body string) (int, http.Header, string)) {
	t.Helper()
	for _, fixture := range []struct{ key, body string }{
		{"a-far", `{"values":[2,0,0],"metadata":{"title":"Tax invoice","category":"billing"}}`},
		{"z-near", `{"values":[1,0,0],"metadata":{"title":"Duplicate charge","category":"billing"}}`},
		{"x-exact", `{"values":[0.9,0,0],"metadata":{"title":"Late shipment","category":"delivery"}}`},
	} {
		status, _, body := request(http.MethodPut, "/support/cases/"+fixture.key+"/vector", fixture.body)
		if status != http.StatusNoContent {
			t.Fatalf("put %s: HTTP %d %s", fixture.key, status, body)
		}
	}
	query := func(payload string) []s3vectors.Hit[supportCaseMetadata] {
		t.Helper()
		status, _, body := request(http.MethodPost, "/support/cases/search", payload)
		var hits []s3vectors.Hit[supportCaseMetadata]
		if err := json.Unmarshal([]byte(body), &hits); status != http.StatusOK || err != nil || hits == nil {
			t.Fatalf("search: HTTP %d %s (%v)", status, body, err)
		}
		return hits
	}
	hits := query(`{"values":[0.9,0,0],"top_k":3}`)
	if len(hits) != 3 || hits[0].Key != "x-exact" || hits[1].Key != "z-near" || hits[2].Key != "a-far" ||
		hits[0].Distance != 0 || math.Abs(float64(hits[1].Distance)-0.1) > 0.0001 || math.Abs(float64(hits[2].Distance)-1.1) > 0.0001 {
		t.Fatalf("unexpected service ranking and distances: %+v", hits)
	}
	hits = query(`{"values":[0.9,0,0],"top_k":2,"category":"billing"}`)
	if len(hits) != 2 || hits[0].Key != "z-near" || hits[1].Key != "a-far" || hits[0].Distance >= hits[1].Distance ||
		hits[0].Metadata != (supportCaseMetadata{Category: "billing", Title: "Duplicate charge"}) ||
		hits[1].Metadata != (supportCaseMetadata{Category: "billing", Title: "Tax invoice"}) {
		t.Fatalf("unexpected filtered hits: %+v", hits)
	}
	if hits := query(`{"values":[0.9,0,0],"category":"missing"}`); len(hits) != 0 {
		t.Fatalf("unmatched category: %+v", hits)
	}
	if status, _, _ := request(http.MethodPost, "/support/cases/search", `{"values":[0.9,0],"category":"billing"}`); status != http.StatusBadRequest {
		t.Fatalf("wrong dimension: HTTP %d", status)
	}
}
