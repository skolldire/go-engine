package table_test

import (
	"context"
	"errors"
	"fmt"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/table"
	"github.com/skolldire/go-engine/aws/table/tabletest"
)

func checkExample(err error) {
	if err != nil {
		panic(err)
	}
}
func seeded(ctx context.Context) *tabletest.Store[order] {
	s := tabletest.New(func(item order) table.Key { return table.Key{PK: item.ID} })
	checkExample(s.Put(ctx, order{ID: "42", Item: "book"}))
	return s
}

func ExampleClient_Get() {
	ctx := context.Background()
	s := seeded(ctx)
	row, err := s.Get(ctx, table.Key{PK: "42"})
	checkExample(err)
	fmt.Println(row.Item)
	// Output: book
}

func ExampleClient_Put() {
	ctx := context.Background()
	s := seeded(ctx)
	checkExample(s.Put(ctx, order{ID: "42", Item: "pen"}))
	row, err := s.Get(ctx, table.Key{PK: "42"})
	checkExample(err)
	fmt.Println(row.Item)
	// Output: pen
}

func ExampleClient_Delete() {
	ctx := context.Background()
	s := seeded(ctx)
	checkExample(s.Delete(ctx, table.Key{PK: "42"}))
	_, err := s.Get(ctx, table.Key{PK: "42"})
	fmt.Println(errors.Is(err, core.ErrNotFound))
	// Output: true
}

func ExampleClient_Update() {
	ctx := context.Background()
	s := seeded(ctx)
	checkExample(s.Update(ctx, table.Key{PK: "42"}, map[string]any{"Item": "pen"}))
	row, err := s.Get(ctx, table.Key{PK: "42"})
	checkExample(err)
	fmt.Println(row.Item)
	// Output: pen
}

func ExampleClient_Query() {
	ctx := context.Background()
	s := seeded(ctx)
	for row, err := range s.Query(ctx, "42", table.QueryOptions{}) {
		checkExample(err)
		fmt.Println(row.Item)
	}
	// Output: book
}

func ExampleClient_Transaction() {
	ctx := context.Background()
	s := seeded(ctx)
	item := order{ID: "42", Item: "pen"}
	checkExample(s.Transaction(ctx, table.Write[order]{Put: &item}))
	row, err := s.Get(ctx, table.Key{PK: "42"})
	checkExample(err)
	fmt.Println(row.Item)
	// Output: pen
}
