package table

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/skolldire/go-engine/aws/core"
)

type order struct {
	ID   string `dynamo:"pk"`
	Item string
}

func TestAWSEmulator(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		t.Skip("requires AWS Emulator DynamoDB")
	}
	ctx := t.Context()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: endpoint})
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("orders-%d", time.Now().UnixNano())
	client, err := New[order](session, Config{Name: name}, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = client.Raw().CreateTable(ctx, &dynamodb.CreateTableInput{TableName: aws.String(name),
		BillingMode:          types.BillingModePayPerRequest,
		KeySchema:            []types.KeySchemaElement{{AttributeName: aws.String("ID"), KeyType: types.KeyTypeHash}},
		AttributeDefinitions: []types.AttributeDefinition{{AttributeName: aws.String("ID"), AttributeType: types.ScalarAttributeTypeS}},
	}); err != nil {
		t.Fatal(err)
	}
	waiter := dynamodb.NewTableExistsWaiter(client.Raw(), func(options *dynamodb.TableExistsWaiterOptions) {
		options.MinDelay = time.Second
		options.MaxDelay = 3 * time.Second
	})
	if err := waiter.Wait(ctx, &dynamodb.DescribeTableInput{TableName: aws.String(name)}, 30*time.Second); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := client.Raw().DeleteTable(ctx, &dynamodb.DeleteTableInput{TableName: aws.String(name)}); err != nil {
			t.Error(err)
		}
	}()
	key := Key{PK: "42"}
	o := order{ID: "42", Item: "book"}
	if err = client.Transaction(ctx, Write[order]{Put: &o}); err != nil {
		t.Fatal(err)
	}
	if err = client.Update(ctx, key, map[string]any{"Item": "pen"}); err != nil {
		t.Fatal(err)
	}
	if got, err := client.Get(ctx, key); err != nil || got.Item != "pen" {
		t.Fatal(got, err)
	}
	seen := 0
	for row, err := range client.Query(ctx, "42", QueryOptions{PageSize: 1}) {
		if err != nil || row.Item != "pen" {
			t.Fatal(row, err)
		}
		seen++
	}
	if seen != 1 {
		t.Fatal(seen)
	}
	if err := client.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
}
