package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	ddbtypes "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/skolldire/go-engine/aws/core"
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
	var result receipt
	if err := json.Unmarshal(run(ctx, s, []byte("Synthetic receipt for the fixture extractor")), &result); err != nil {
		t.Fatal(err)
	}
	if result.Status != "processed" || result.Category != "office" || result.Invoice == nil {
		t.Fatal(result)
	}
}
