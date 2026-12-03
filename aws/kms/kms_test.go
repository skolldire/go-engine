package kms

import (
	"errors"
	"testing"

	"github.com/skolldire/go-engine/aws/core"
)

func TestRejectInvalidInputBeforeNetwork(t *testing.T) {
	client := new(Client)
	for _, size := range []int{0, 4097} {
		if _, err := client.Encrypt(t.Context(), make([]byte, size), nil); !errors.Is(err, core.ErrInvalidInput) {
			t.Fatalf("encrypt %d bytes: %v", size, err)
		}
	}
	for _, size := range []int{0, 6145} {
		if _, err := client.Decrypt(t.Context(), make([]byte, size), nil); !errors.Is(err, core.ErrInvalidInput) {
			t.Fatalf("decrypt %d bytes: %v", size, err)
		}
	}
}

func FuzzAlias(f *testing.F) {
	f.Add("alias/order-notes")
	f.Add("arn:aws:kms:us-east-1:123456789012:key/example")
	f.Fuzz(func(t *testing.T, alias string) {
		invalid := (Config{Alias: alias}).Validate()
		if invalid != nil && !errors.Is(invalid, core.ErrInvalidInput) {
			t.Fatal(invalid)
		}
	})
}
