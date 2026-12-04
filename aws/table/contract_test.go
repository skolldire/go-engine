package table_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/table"
	"github.com/skolldire/go-engine/aws/table/tabletest"
)

type row struct {
	PK    string `dynamo:"pk"`
	SK    string `dynamo:"sk"`
	Total int64
}

type rangeTable interface {
	Get(context.Context, table.Key) (row, error)
	Transact(context.Context, string, ...table.Action) error
	QueryPageWithSort(context.Context, any, table.PageOptions, table.SortCondition) (table.Page[row], error)
}

func tableContract(t *testing.T, client rangeTable) {
	t.Helper()
	ctx := t.Context()
	key := func(sk string) table.Key { return table.Key{PK: "tenant", SK: sk} }
	for _, sk := range []string{"a", "b", "c", "d"} {
		if err := client.Transact(ctx, "", table.Action{Key: key(sk), Put: map[string]any{"Total": int64(1)}}); err != nil {
			t.Fatal(err)
		}
	}
	err := client.Transact(ctx, "",
		table.Action{Key: key("b"), Add: map[string]int64{"Total": 2}},
		table.Action{Key: key("a"), Delete: true, Condition: table.Condition{Attribute: "Total", Equals: 99}},
	)
	var tx *table.TransactionError
	if !errors.As(err, &tx) || !reflect.DeepEqual(tx.FailedActions, []int{1}) || !errors.Is(err, table.ErrConditionFailed) {
		t.Fatal(err)
	}
	if got, err := client.Get(ctx, key("b")); err != nil || got.Total != 1 {
		t.Fatal(got, err)
	}
	if err := client.Transact(ctx, "", table.Action{Key: key("b"), Add: map[string]int64{"Total": 2}}); err != nil {
		t.Fatal(err)
	}
	if got, err := client.Get(ctx, key("b")); err != nil || got.Total != 3 {
		t.Fatal(got, err)
	}
	for _, tc := range []struct {
		operator string
		end      any
		want     string
	}{
		{table.SortEqual, nil, "b"}, {table.SortLess, nil, "a"}, {table.SortLessOrEqual, nil, "ab"}, {table.SortGreater, nil, "cd"},
		{table.SortGreaterOrEqual, nil, "bcd"}, {table.SortBetween, "c", "bc"}, {table.SortBeginsWith, nil, "b"},
	} {
		opts := table.PageOptions{QueryOptions: table.QueryOptions{PageSize: 1}}
		if len(tc.want) == 1 {
			opts.QueryOptions.PageSize = 0
		}
		sort := table.SortCondition{Operator: tc.operator, Value: "b", End: tc.end}
		var got string
		for {
			page, err := client.QueryPageWithSort(ctx, "tenant", opts, sort)
			if err != nil {
				t.Fatal(tc.operator, err, errors.Unwrap(err))
			}
			for _, r := range page.Items {
				got += r.SK
			}
			if page.Next == "" {
				break
			}
			opts.Cursor = page.Next
			if _, err := client.QueryPageWithSort(ctx, "tenant", opts, table.SortCondition{Operator: table.SortEqual, Value: "other"}); !errors.Is(err, core.ErrInvalidInput) {
				t.Fatal("cursor scope", err)
			}
		}
		if got != tc.want {
			t.Fatalf("%s returned %q, want %q", tc.operator, got, tc.want)
		}
	}
}

func TestFakeTableContract(t *testing.T) {
	tableContract(t, tabletest.New(func(v row) table.Key { return table.Key{PK: v.PK, SK: v.SK} }))
}

func TestAWSEmulatorTableContract(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		return
	}
	ctx := t.Context()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: endpoint})
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("range-contract-%d", time.Now().UnixNano())
	client, err := table.New[row](session, table.Config{Name: name}, table.Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Raw().CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName: &name, BillingMode: types.BillingModePayPerRequest,
		KeySchema:            []types.KeySchemaElement{{AttributeName: aws.String("PK"), KeyType: types.KeyTypeHash}, {AttributeName: aws.String("SK"), KeyType: types.KeyTypeRange}},
		AttributeDefinitions: []types.AttributeDefinition{{AttributeName: aws.String("PK"), AttributeType: types.ScalarAttributeTypeS}, {AttributeName: aws.String("SK"), AttributeType: types.ScalarAttributeTypeS}},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := client.Raw().DeleteTable(context.WithoutCancel(ctx), &dynamodb.DeleteTableInput{TableName: &name}); err != nil {
			t.Error(err)
		}
	})
	waiter := dynamodb.NewTableExistsWaiter(client.Raw(), func(opts *dynamodb.TableExistsWaiterOptions) {
		opts.MinDelay = time.Second
	})
	if err := waiter.Wait(ctx, &dynamodb.DescribeTableInput{TableName: &name}, 20*time.Second); err != nil {
		t.Fatal(err)
	}
	tableContract(t, client)
}

func FuzzSortCondition(f *testing.F) {
	f.Add(table.SortBetween, "a", "z")
	f.Add("invalid", "a", "")
	f.Fuzz(func(t *testing.T, op, a, b string) {
		fake := tabletest.New(func(v row) table.Key { return table.Key{PK: v.PK, SK: v.SK} })
		s := table.SortCondition{Operator: op, Value: a}
		if b != "" {
			s.End = b
		}
		_, _ = fake.QueryPageWithSort(t.Context(), "tenant", table.PageOptions{}, s)
	})
}

func ExampleClient_QueryPageWithSort() {
	fmt.Println(table.SortCondition{Operator: table.SortBetween, Value: "2026-01", End: "2026-12"})
	// Output: {BETWEEN 2026-01 2026-12}
}

func ExampleClient_Transact() {
	ctx := context.Background()
	client := tabletest.New(func(v row) table.Key { return table.Key{PK: v.PK, SK: v.SK} })
	key := table.Key{PK: "tenant", SK: "total"}
	if err := client.Transact(ctx, "", table.Action{Key: key, Add: map[string]int64{"Total": 2}}); err != nil {
		panic(err)
	}
	value, err := client.Get(ctx, key)
	fmt.Println(value.Total, err)
	// Output: 2 <nil>
}
