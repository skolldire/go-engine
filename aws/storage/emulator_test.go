package storage

import (
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/skolldire/go-engine/aws/core"
)

func TestAWSEmulator(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		t.Skip("requires AWS Emulator S3")
	}
	ctx := t.Context()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: endpoint})
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("orders-%d", time.Now().UnixNano())
	client, err := New(session, Config{Bucket: name}, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	bucket := aws.String(name)
	if _, err = client.Raw().CreateBucket(ctx, &s3.CreateBucketInput{Bucket: bucket}); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := client.Delete(ctx, "order/42"); err != nil {
			t.Error(err)
		}
		if _, err := client.Raw().DeleteBucket(ctx, &s3.DeleteBucketInput{Bucket: bucket}); err != nil {
			t.Error(err)
		}
	}()
	t.Run("direct_upload", func(t *testing.T) { testDirectUpload(t, client) })
	t.Run("open", func(t *testing.T) { testOpen(t, client) })
	t.Run("multipart", func(t *testing.T) { testMultipart(t, client) })
	if err = PutJSON(ctx, client, "order/42", 42); err != nil {
		t.Fatal(err)
	}
	if got, err := GetJSON[int](ctx, client, "order/42"); err != nil || got != 42 {
		t.Fatalf("got %d, %v", got, err)
	}
	if _, err := client.Get(ctx, "missing"); !errors.Is(err, core.ErrNotFound) {
		t.Fatal(err)
	}
	if ok, err := client.Exists(ctx, "order/42"); !ok || err != nil {
		t.Fatal(ok, err)
	}
	seen := 0
	for item, err := range client.List(ctx, "order/") {
		if err != nil || item.Key != "order/42" {
			t.Fatal(item, err)
		}
		seen++
	}
	if seen != 1 {
		t.Fatal(seen)
	}
	var port Storage = client
	for _, sign := range []func() (string, error){
		func() (string, error) { return port.PresignGetURL(ctx, "order/42", time.Minute) },
		func() (string, error) { return port.PresignPutURL(ctx, "order/42", time.Minute) },
	} {
		if url, err := sign(); url == "" || err != nil {
			t.Fatal(err)
		}
	}
}
