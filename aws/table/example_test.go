package table_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/table"
	"github.com/skolldire/go-engine/aws/table/tabletest"
)

type order struct {
	ID   string `dynamo:"pk"`
	Item string
}

func handle(err error) {
	if err != nil {
		panic(err)
	}
}

func Example() {
	ctx := context.Background()
	port := tabletest.New(func(value order) table.Key { return table.Key{PK: value.ID} })
	handle(port.Put(ctx, order{ID: "42", Item: "book"}))
	value, err := port.Get(ctx, table.Key{PK: "42"})
	handle(err)
	fmt.Println(value.Item)
	// Output: book
}

func FuzzConfig(f *testing.F) {
	f.Add("orders")
	f.Add("")
	f.Fuzz(func(t *testing.T, value string) {
		cfg := table.Config{Name: "orders"}
		cfg.Name = value
		if err := cfg.Validate(); err != nil && !errors.Is(err, core.ErrInvalidInput) {
			t.Fatal(err)
		}
	})
}
