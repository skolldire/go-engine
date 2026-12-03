package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/dynamodbstreams"
)

func provisionDynamoOrders(t *testing.T, ctx context.Context, session *core.Session, name string) *dynamodbstreams.Client {
	t.Helper()
	native := dynamodb.NewFromConfig(session.Raw())
	_, err := native.CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName: aws.String(name), BillingMode: types.BillingModePayPerRequest,
		AttributeDefinitions: []types.AttributeDefinition{{AttributeName: aws.String("id"), AttributeType: types.ScalarAttributeTypeS}},
		KeySchema:            []types.KeySchemaElement{{AttributeName: aws.String("id"), KeyType: types.KeyTypeHash}},
		StreamSpecification:  &types.StreamSpecification{StreamEnabled: aws.Bool(true), StreamViewType: types.StreamViewTypeNewAndOldImages},
	})
	if err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := native.DeleteTable(ctx, &dynamodb.DeleteTableInput{TableName: aws.String(name)})
		return err
	})
	waiter := dynamodb.NewTableExistsWaiter(native, func(options *dynamodb.TableExistsWaiterOptions) {
		options.MinDelay, options.MaxDelay = 100*time.Millisecond, 500*time.Millisecond
	})
	if err := waiter.Wait(ctx, &dynamodb.DescribeTableInput{TableName: aws.String(name)}, 10*time.Second); err != nil {
		t.Fatal(err)
	}
	stream, err := dynamodbstreams.New(session, dynamodbstreams.Config{Table: name})
	if err != nil {
		t.Fatal(err)
	}
	return stream
}

func checkDynamoProjection(t *testing.T, ctx context.Context, db *sql.DB, stream *dynamodbstreams.Client, request func(method, path, payload string) (int, http.Header, string)) {
	t.Helper()
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	const path = "/orders/dynamo/52"
	var changes []dynamodbstreams.Change[streamOrder]
	for _, sample := range []struct {
		input     string
		quantity  int
		operation dynamodbstreams.Operation
	}{
		{`{"sku":"book","quantity":2}`, 2, dynamodbstreams.Insert},
		{`{"sku":"book","quantity":5}`, 5, dynamodbstreams.Modify},
	} {
		if code, _, body := request(http.MethodPut, path, sample.input); code != http.StatusNoContent {
			t.Fatalf("DynamoDB PUT: HTTP %d %s", code, body)
		}
		for {
			code, _, body := request(http.MethodGet, path+"/projection", "")
			if code == http.StatusOK {
				var change dynamodbstreams.Change[streamOrder]
				if err := json.Unmarshal([]byte(body), &change); err != nil {
					t.Fatal(err)
				}
				if change.Operation == sample.operation {
					if change.Key.ID != "52" || change.New == nil || *change.New != (streamOrder{ID: "52", SKU: "book", Quantity: sample.quantity}) {
						t.Fatalf("projected image: %s", body)
					}
					if sample.operation == dynamodbstreams.Insert && change.Old != nil ||
						sample.operation == dynamodbstreams.Modify && (change.Old == nil || *change.Old != *changes[0].New) {
						t.Fatalf("unexpected old image: %s", body)
					}
					var sequence string
					err := db.QueryRowContext(ctx, `SELECT sequence FROM dynamo_order_checkpoints WHERE shard=?`, change.Shard).Scan(&sequence)
					if err != nil && !errors.Is(err, sql.ErrNoRows) {
						t.Fatal(err)
					}
					if sequence == change.Sequence {
						changes = append(changes, change)
						break
					}
				}
			} else if code != http.StatusNotFound {
				t.Fatalf("projection GET: HTTP %d %s", code, body)
			}
			select {
			case <-ctx.Done():
				t.Fatalf("projection and checkpoint did not reach %s: %v", sample.operation, ctx.Err())
			case <-time.After(100 * time.Millisecond):
			}
		}
	}

	checkpoints := testStreamCheckpoints{}
	stop := errors.New("stop checkpoint probe")
	consume := func(failOn string) error {
		return dynamodbstreams.Consume(ctx, stream, checkpoints, func(_ context.Context, change dynamodbstreams.Change[streamOrder]) error {
			if change.ID == failOn {
				return stop
			}
			if change.ID != changes[0].ID {
				t.Fatalf("unexpected change: %+v", change)
			}
			return nil
		})
	}
	if err := consume(changes[1].ID); !errors.Is(err, stop) || len(checkpoints) != 1 {
		t.Fatalf("failed checkpoint probe: %v, %v", checkpoints, err)
	}
	for _, sequence := range checkpoints {
		if sequence != changes[0].Sequence {
			t.Fatalf("checkpoint advanced past failed handler: %q", sequence)
		}
	}
	count := 0
	err := dynamodbstreams.Consume(ctx, stream, checkpoints, func(_ context.Context, change dynamodbstreams.Change[streamOrder]) error {
		count++
		if change.ID != changes[1].ID {
			t.Fatalf("resumed before last checkpoint: %+v", change)
		}
		return stop
	})
	if !errors.Is(err, stop) || count != 1 {
		t.Fatalf("resume: %d records, %v", count, err)
	}
}

type testStreamCheckpoints map[[2]string]string

func (s testStreamCheckpoints) Load(_ context.Context, arn, shard string) (string, error) {
	return s[[2]string{arn, shard}], nil
}
func (s testStreamCheckpoints) Save(_ context.Context, arn, shard, seq string) error {
	s[[2]string{arn, shard}] = seq
	return nil
}
