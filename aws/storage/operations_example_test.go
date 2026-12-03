package storage_test

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/skolldire/go-engine/aws/storage"
	"github.com/skolldire/go-engine/aws/storage/storagetest"
)

func checkExample(err error) {
	if err != nil {
		panic(err)
	}
}
func seeded(ctx context.Context) *storagetest.Store {
	s := storagetest.New()
	checkExample(storage.PutJSON(ctx, s, "order", 42))
	return s
}

func ExampleClient_Put() {
	ctx := context.Background()
	s := storagetest.New()
	checkExample(s.Put(ctx, "order", strings.NewReader("42")))
	v, err := s.Exists(ctx, "order")
	checkExample(err)
	fmt.Println(v)
	// Output: true
}

func ExamplePutJSON() {
	ctx := context.Background()
	s := storagetest.New()
	checkExample(storage.PutJSON(ctx, s, "order", 42))
	body, err := s.Get(ctx, "order")
	checkExample(err)
	fmt.Println(string(body))
	// Output: 42
}

func ExampleClient_Get() {
	ctx := context.Background()
	s := seeded(ctx)
	body, err := s.Get(ctx, "order")
	checkExample(err)
	fmt.Println(string(body))
	// Output: 42
}

func ExampleGetJSON() {
	ctx := context.Background()
	s := seeded(ctx)
	v, err := storage.GetJSON[int](ctx, s, "order")
	checkExample(err)
	fmt.Println(v)
	// Output: 42
}

func ExampleClient_Delete() {
	ctx := context.Background()
	s := seeded(ctx)
	checkExample(s.Delete(ctx, "order"))
	ok, err := s.Exists(ctx, "order")
	checkExample(err)
	fmt.Println(ok)
	// Output: false
}

func ExampleClient_Exists() {
	ctx := context.Background()
	s := seeded(ctx)
	ok, err := s.Exists(ctx, "order")
	checkExample(err)
	fmt.Println(ok)
	// Output: true
}

func ExampleClient_List() {
	ctx := context.Background()
	s := seeded(ctx)
	for item, err := range s.List(ctx, "ord") {
		checkExample(err)
		fmt.Println(item.Key)
	}
	// Output: order
}

func ExampleClient_PresignGetURL() {
	ctx := context.Background()
	var s storage.Storage = seeded(ctx)
	url, err := s.PresignGetURL(ctx, "order", time.Minute)
	checkExample(err)
	fmt.Println(url)
	// Output: https://storage.example.test/get/order
}

func ExampleClient_PresignPutURL() {
	ctx := context.Background()
	var s storage.Storage = seeded(ctx)
	url, err := s.PresignPutURL(ctx, "order", time.Minute)
	checkExample(err)
	fmt.Println(url)
	// Output: https://storage.example.test/put/order
}
