package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	ddbtypes "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/durable"
	"github.com/skolldire/go-engine/aws/table"
)

func TestAWSEmulatorReceiptPipeline(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		t.Skip("requires AWS Emulator")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	s := load(ctx)
	name := fmt.Sprintf("receipt-ai-%d", time.Now().UnixNano())
	s.AWS.Endpoint, s.Bucket, s.Queue, s.Table = endpoint, name, name, name
	session, err := core.Load(ctx, s.AWS)
	if err != nil {
		t.Fatal(err)
	}
	objects := s3.NewFromConfig(session.Raw(), func(o *s3.Options) { o.UsePathStyle = true })
	if _, err := objects.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: &name}); err != nil {
		t.Fatal(err)
	}
	queues := sqs.NewFromConfig(session.Raw())
	if _, err := queues.CreateQueue(ctx, &sqs.CreateQueueInput{QueueName: &name}); err != nil {
		t.Fatal(err)
	}
	db := dynamodb.NewFromConfig(session.Raw())
	pk, sk := "PK", "SK"
	if _, err := db.CreateTable(ctx, &dynamodb.CreateTableInput{TableName: &name, BillingMode: ddbtypes.BillingModePayPerRequest,
		KeySchema:            []ddbtypes.KeySchemaElement{{AttributeName: &pk, KeyType: ddbtypes.KeyTypeHash}, {AttributeName: &sk, KeyType: ddbtypes.KeyTypeRange}},
		AttributeDefinitions: []ddbtypes.AttributeDefinition{{AttributeName: &pk, AttributeType: ddbtypes.ScalarAttributeTypeS}, {AttributeName: &sk, AttributeType: ddbtypes.ScalarAttributeTypeS}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := dynamodb.NewTableExistsWaiter(db).Wait(ctx, &dynamodb.DescribeTableInput{TableName: &name}, 20*time.Second); err != nil {
		t.Fatal(err)
	}
	assertDurableTransaction(t, ctx, session, name)
	var result receipt
	if err := json.Unmarshal(run(ctx, s, []byte("Synthetic receipt for the fixture extractor")), &result); err != nil {
		t.Fatal(err)
	}
	if result.Status != "processed" || result.Category != "office" || result.Invoice == nil {
		t.Fatal(result)
	}
}

func assertDurableTransaction(t *testing.T, ctx context.Context, session *core.Session, name string) {
	t.Helper()
	rows, err := table.New[durable.Record](session, table.Config{Name: name}, table.Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	client, err := durable.New(rows)
	if err != nil {
		t.Fatal(err)
	}
	aggregate := "tenant#invoice"
	total := table.Key{PK: "tenant", SK: "application#total"}
	_, err = client.Create(ctx, aggregate, []byte(`{"status":"pending"}`), durable.WriteOptions{Additional: []table.Action{{Key: total, Put: map[string]any{"Version": int64(0)}}}})
	if err != nil {
		t.Fatal(err)
	}
	opts := durable.WriteOptions{Additional: []table.Action{{Key: total, Add: map[string]int64{"Version": 1}}}}
	for i := range 2 {
		applied, err := client.ApplyOnceWithOptions(ctx, aggregate, "worker", "event", []byte(`{}`), []byte(`{"status":"done"}`), 1, opts)
		if err != nil || applied != (i == 0) {
			t.Fatal(applied, err)
		}
	}
	bad := durable.WriteOptions{Additional: []table.Action{{Key: total, Delete: true, Condition: table.Condition{Attribute: "Version", Equals: 99}}}}
	_, err = client.Create(ctx, "tenant#rollback", []byte(`{}`), bad)
	var failure *durable.WriteError
	if !errors.As(err, &failure) || len(failure.Failures) != 1 || failure.Failures[0].Row != "additional" {
		t.Fatal(err)
	}
	if _, _, err := client.State(ctx, "tenant#rollback"); !errors.Is(err, table.ErrNotFound) {
		t.Fatal(err)
	}
	got, err := rows.Get(ctx, total)
	if err != nil || got.Version != 1 {
		t.Fatal(got, err)
	}
}
