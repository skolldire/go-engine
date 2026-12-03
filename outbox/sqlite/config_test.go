package sqlite

import (
	"errors"
	"testing"

	"github.com/skolldire/go-engine/outbox"
)

func TestDefaults(t *testing.T) {
	if err := DefaultConfig().Validate(); err != nil {
		t.Fatal(err)
	}
	if err := DefaultStoreConfig().Validate(); err != nil {
		t.Fatal(err)
	}
	if _, err := NewWriter(nil, DefaultConfig()); !errors.Is(err, outbox.ErrInvalidConfig) {
		t.Fatal(err)
	}
	if _, err := NewStore(nil, DefaultStoreConfig()); !errors.Is(err, outbox.ErrInvalidConfig) {
		t.Fatal(err)
	}
}

func FuzzTable(f *testing.F) {
	f.Add("outbox")
	f.Add("bad table")
	f.Fuzz(func(t *testing.T, name string) {
		writer, store := DefaultConfig(), DefaultStoreConfig()
		writer.Table, store.Table = name, name
		if (writer.Validate() == nil) != (store.Validate() == nil) {
			t.Fatal("inconsistent table validation")
		}
	})
}
