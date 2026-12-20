package table

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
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

func TestSingleKeyQueryStopsAtUniqueRow(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			ExclusiveStartKey map[string]any
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil || len(request.ExclusiveStartKey) != 0 {
			http.Error(w, "unexpected query restart", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/x-amz-json-1.0")
		_, _ = w.Write([]byte(`{"Items":[{"ID":{"S":"42"},"Item":{"S":"pen"}}],"LastEvaluatedKey":{"ID":{"S":"42"}}}`))
	}))
	defer server.Close()
	ctx := t.Context()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	client, err := New[order](session, Config{Name: "orders"}, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	checkSingleKeyQuery(t, client, Key{PK: "42"})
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
		BillingMode:            types.BillingModePayPerRequest,
		KeySchema:              []types.KeySchemaElement{{AttributeName: aws.String("ID"), KeyType: types.KeyTypeHash}},
		AttributeDefinitions:   []types.AttributeDefinition{{AttributeName: aws.String("ID"), AttributeType: types.ScalarAttributeTypeS}, {AttributeName: aws.String("Item"), AttributeType: types.ScalarAttributeTypeS}},
		GlobalSecondaryIndexes: []types.GlobalSecondaryIndex{{IndexName: aws.String("items-index"), KeySchema: []types.KeySchemaElement{{AttributeName: aws.String("Item"), KeyType: types.KeyTypeHash}}, Projection: &types.Projection{ProjectionType: types.ProjectionTypeAll}}},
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
	checkSingleKeyQuery(t, client, key)
	stale := order{ID: "42", Item: "stale"}
	if err := client.TransactionConditional(ctx, "", ConditionalWrite[order]{Write: Write[order]{Put: &stale}, Condition: Condition{Attribute: "Item", Equals: "book"}}); !errors.Is(err, ErrConditionFailed) {
		t.Fatal(err)
	}
	second := order{ID: "43", Item: "pen"}
	if err := client.TransactionConditional(ctx, "", ConditionalWrite[order]{Write: Write[order]{Put: &second}, Condition: Condition{Attribute: "ID", Absent: true}}); err != nil {
		t.Fatal(err)
	}
	opts := PageOptions{QueryOptions: QueryOptions{PageSize: 1}, Index: &Index{Name: "items-index", PartitionKey: "Item"}}
	first, err := client.QueryPage(ctx, "pen", opts)
	if err != nil || len(first.Items) != 1 || first.Next == "" {
		t.Fatal(first, err)
	}
	opts.Cursor = first.Next
	if _, err := client.QueryPage(ctx, "book", opts); !errors.Is(err, core.ErrInvalidInput) {
		t.Fatal(err)
	}
	next, err := client.QueryPage(ctx, "pen", opts)
	if err != nil || len(next.Items) != 1 || next.Items[0].ID == first.Items[0].ID {
		t.Fatal(next, err)
	}

	start := make(chan struct{})
	outcomes := make(chan error, 2)
	for _, item := range []string{"new-a", "new-b"} {
		go func() {
			<-start
			value := order{ID: "42", Item: item}
			outcomes <- client.TransactionConditional(ctx, "", ConditionalWrite[order]{Write: Write[order]{Put: &value}, Condition: Condition{Attribute: "Item", Equals: "pen"}})
		}()
	}
	close(start)
	applied := 0
	for range 2 {
		err := <-outcomes
		if err == nil {
			applied++
		} else if !errors.Is(err, ErrConditionFailed) {
			t.Fatal(err)
		}
	}
	if applied != 1 {
		t.Fatal("successful concurrent writes:", applied)
	}

	if err := client.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
}

func checkSingleKeyQuery(t *testing.T, client *Client[order], key Key) {
	t.Helper()
	ctx := t.Context()
	page, err := client.QueryPage(ctx, key.PK, PageOptions{QueryOptions: QueryOptions{PageSize: 1}})
	if err != nil || len(page.Items) != 1 || page.Items[0].Item != "pen" || page.Next != "" {
		t.Fatalf("single-key query should end after one row: %+v, %v", page, err)
	}
	seen := 0
	for row, err := range client.Query(ctx, key.PK, QueryOptions{PageSize: 1}) {
		if err != nil {
			t.Fatalf("query after %d items: %v", seen, err)
		}
		if row.Item != "pen" {
			t.Fatal(row)
		}
		seen++
	}
	if seen != 1 {
		t.Fatal(seen)
	}
}
