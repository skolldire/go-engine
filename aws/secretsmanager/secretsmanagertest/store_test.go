package secretsmanagertest

import (
	"errors"
	"testing"

	"github.com/skolldire/go-engine/aws/core"
)

func TestSnapshot(t *testing.T) {
	values := map[string]string{"api": "token"}
	store := New(values)
	values["api"] = "changed"
	if got, err := store.Get(t.Context(), "api"); err != nil || got != "token" {
		t.Fatal(got, err)
	}
	if _, err := store.Get(t.Context(), "missing"); !errors.Is(err, core.ErrNotFound) {
		t.Fatal(err)
	}
}
