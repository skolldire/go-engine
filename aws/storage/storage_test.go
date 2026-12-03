package storage_test

import (
	"errors"
	"io"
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
	stream, err := port.Open(ctx, "order", &storage.ByteRange{Start: 1})
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(stream.Body)
	if err := errors.Join(err, stream.Body.Close()); err != nil {
		t.Fatal(err)
	}
	if string(data) != "2" || stream.ContentRange != "bytes 1-1/2" || stream.Size != 1 {
		t.Fatalf("stream=%+v, body=%q", stream, data)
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
