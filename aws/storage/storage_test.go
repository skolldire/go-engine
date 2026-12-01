package storage_test

import (
	"errors"
	"testing"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/storage"
	"github.com/skolldire/go-engine/aws/storage/storagetest"
)

func TestFake(t *testing.T) {
	ctx := t.Context()
	port := storagetest.New()
	if err := storage.PutJSON(ctx, port, "order", 42); err != nil {
		t.Fatal(err)
	}
	_, err := storage.GetJSON[int](ctx, port, "order")
	if err != nil {
		t.Fatal(err)
	}
}
func FuzzConfig(f *testing.F) {
	f.Add("orders")
	f.Fuzz(func(t *testing.T, input string) {
		err := (storage.Config{Bucket: input}).Validate()
		if err != nil && !errors.Is(err, core.ErrInvalidInput) {
			t.Fatal(err)
		}
	})
}
