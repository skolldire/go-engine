package pubsub_test

import (
	"errors"
	"testing"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/pubsub"
	"github.com/skolldire/go-engine/aws/pubsub/pubsubtest"
)

func TestFake(t *testing.T) {
	ctx := t.Context()
	port := pubsubtest.New()

	_, err := port.Publish(ctx, "orders", 42, nil)
	if err != nil {
		t.Fatal(err)
	}
}
func FuzzConfig(f *testing.F) {
	f.Add(128)
	f.Fuzz(func(t *testing.T, size int) {
		err := (pubsub.Config{MaxCachedTopics: int(size)}).Validate()
		if err != nil && !errors.Is(err, core.ErrInvalidInput) {
			t.Fatal(err)
		}
	})
}
