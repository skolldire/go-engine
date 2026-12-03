package secrets_test

import (
	"errors"
	"testing"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/secrets"
	"github.com/skolldire/go-engine/aws/secrets/secretstest"
)

func TestFake(t *testing.T) {
	ctx := t.Context()
	port := secretstest.New(map[string]string{"order": "42"})

	_, err := secrets.GetJSON[int](ctx, port, "order")
	if err != nil {
		t.Fatal(err)
	}
}
func FuzzConfig(f *testing.F) {
	f.Add(128)
	f.Fuzz(func(t *testing.T, size int) {
		err := (secrets.Config{MaxEntries: int(size)}).Validate()
		if err != nil && !errors.Is(err, core.ErrInvalidInput) {
			t.Fatal(err)
		}
	})
}
