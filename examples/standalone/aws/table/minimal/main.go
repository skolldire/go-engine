package main

import (
	"context"
	"fmt"

	"github.com/skolldire/go-engine/aws/table"
	"github.com/skolldire/go-engine/aws/table/tabletest"
)

type order struct {
	ID   string `dynamo:"pk"`
	Item string
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	ctx := context.Background()
	port := tabletest.New(func(value order) table.Key { return table.Key{PK: value.ID} })
	check(port.Put(ctx, order{ID: "42", Item: "book"}))
	value, err := port.Get(ctx, table.Key{PK: "42"})
	check(err)
	fmt.Println(value.Item)
}
