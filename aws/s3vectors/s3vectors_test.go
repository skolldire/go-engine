package s3vectors

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/skolldire/go-engine/aws/core"
)

type metadata struct {
	Category string `json:"category"`
	Ticket   int64  `json:"ticket"`
}

func TestPutAndQuery(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "fixture")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "fixture-secret")
	t.Setenv("AWS_SESSION_TOKEN", "")
	const ticket = int64(9007199254740993)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var body struct {
			VectorBucketName, IndexName, NextToken string
			Vectors                                []struct{ Metadata metadata }
			Filter                                 map[string]map[string]string
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			w.WriteHeader(400)
			return
		}
		if body.VectorBucketName != "support" || body.IndexName != "cases" {
			t.Errorf("wrong index %+v", body)
		}
		switch r.URL.Path {
		case "/PutVectors":
			if len(body.Vectors) != 1 || body.Vectors[0].Metadata != (metadata{"billing", ticket}) {
				t.Errorf("metadata changed: %+v", body.Vectors)
			}
			fmt.Fprint(w, `{}`)
		case "/QueryVectors":
			if body.Filter["category"]["$eq"] != "billing" {
				t.Error("missing equality filter")
			}
			if body.NextToken == "" {
				fmt.Fprintf(w, `{"vectors":[{"key":"near","distance":0.1,"metadata":{"category":"billing","ticket":%d}}],"nextToken":"page2"}`, ticket)
			} else {
				fmt.Fprint(w, `{"vectors":[{"key":"far","distance":1.5,"metadata":{"category":"billing"}}]}`)
			}
		default:
			t.Errorf("unexpected operation: %s", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	ctx := t.Context()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	client, err := New[metadata](session, Config{Bucket: "support", Index: "cases", Dimension: 2}, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Put(ctx, Vector[metadata]{Key: "near", Values: []float32{1, 2}, Metadata: metadata{"billing", ticket}}); err != nil {
		t.Fatal(err)
	}
	hits, err := client.Query(ctx, Query{Values: []float32{1, 1}, TopK: 2, Equals: map[string]string{"category": "billing"}})
	if err != nil || len(hits) != 2 || hits[0].Key != "near" || hits[0].Metadata.Ticket != ticket || hits[0].Distance >= hits[1].Distance {
		t.Fatalf("hits %+v, error %v", hits, err)
	}
	if _, err := client.Query(ctx, Query{Values: []float32{1, float32(math.NaN())}, TopK: 1}); !errors.Is(err, core.ErrInvalidInput) {
		t.Fatalf("non-finite vector: %v", err)
	}
}

func FuzzConfig(f *testing.F) {
	f.Add("support", "cases", 3)
	f.Fuzz(func(t *testing.T, bucket, index string, dimension int) {
		_ = (Config{Bucket: bucket, Index: index, Dimension: dimension}).Validate()
	})
}
