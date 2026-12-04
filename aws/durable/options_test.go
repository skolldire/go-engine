package durable

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/skolldire/go-engine/aws/table"
	"github.com/skolldire/go-engine/aws/table/tabletest"
	"github.com/skolldire/go-engine/outbox"
)

func recordKey(r Record) table.Key { return table.Key{PK: r.PK, SK: r.SK} }

func TestDurableFakeLifecycle(t *testing.T) {
	ctx := t.Context()
	store := tabletest.New(recordKey)
	client, err := New(store)
	if err != nil {
		t.Fatal(err)
	}
	key := table.Key{PK: "tenant", SK: "total"}
	state := []byte(`{"status":"pending"}`)
	create := WriteOptions{Additional: []table.Action{{Key: key, Put: map[string]any{"Version": int64(0)}}}}
	if result, err := client.Create(ctx, "invoice", state, create); err != nil || result.AlreadyExists {
		t.Fatal(result, err)
	}
	if got, version, err := client.State(ctx, "invoice"); err != nil || version != 1 || string(got) != string(state) {
		t.Fatal(string(got), version, err)
	}
	event := outbox.Event{ID: "queued", Topic: "invoice.queued", Body: []byte(`{}`)}
	if err := client.StageWithOptions(ctx, "invoice", []byte(`{"status":"queued"}`), 1, event, WriteOptions{}); err != nil {
		t.Fatal(err)
	}
	if result, err := client.Create(ctx, "invoice", state, create); err != nil || !result.AlreadyExists {
		t.Fatal(result, err)
	}
	if _, err := client.Create(ctx, "invoice", []byte(`{}`), create); !errors.Is(err, ErrCreateConflict) {
		t.Fatal(err)
	}
	if _, err := client.DispatchPage(ctx, "invoice", "", 2, outbox.PublisherFunc(func(_ context.Context, e outbox.Event) error {
		if e.ID != "queued" {
			t.Fatal(e.ID)
		}
		return nil
	})); err != nil {
		t.Fatal(err)
	}
	apply := WriteOptions{Additional: []table.Action{{Key: key, Add: map[string]int64{"Version": 1}}}}
	for i := range 2 {
		applied, err := client.ApplyOnceWithOptions(ctx, "invoice", "worker", event.ID, event.Body, []byte(`{"status":"processed"}`), 2, apply)
		if err != nil || applied != (i == 0) {
			t.Fatal(applied, err)
		}
	}
	if got, err := store.Get(ctx, key); err != nil || got.Version != 1 {
		t.Fatal(got, err)
	}
	_, err = client.Create(ctx, "new", state, WriteOptions{Additional: []table.Action{{Key: key, Delete: true, Condition: table.Condition{Attribute: "Version", Equals: 99}}}})
	var failure *WriteError
	if !errors.As(err, &failure) || len(failure.Failures) != 1 || failure.Failures[0] != (ConditionFailure{Row: "additional", AdditionalIndex: 0}) {
		t.Fatal(err)
	}
	if _, _, err := client.State(ctx, "new"); !errors.Is(err, table.ErrNotFound) {
		t.Fatal(err)
	}
}

func FuzzAdditionalKeys(f *testing.F) {
	f.Add("state")
	f.Add("app#projection")
	f.Fuzz(func(t *testing.T, sk string) {
		client, err := New(tabletest.New(recordKey))
		if err != nil {
			t.Fatal(err)
		}
		_, _ = client.Create(t.Context(), "aggregate", []byte(`{}`), WriteOptions{Additional: []table.Action{{Key: table.Key{PK: "application", SK: sk}, Put: map[string]any{}}}})
	})
}

func ExampleClient_Create() {
	client, err := New(tabletest.New(recordKey))
	if err != nil {
		panic(err)
	}
	result, err := client.Create(context.Background(), "tenant#invoice", []byte(`{"status":"pending"}`), WriteOptions{})
	fmt.Println(result.AlreadyExists, err)
	// Output: false <nil>
}

func ExampleClient_StageWithOptions() {
	ctx := context.Background()
	client, err := New(tabletest.New(recordKey))
	if err != nil {
		panic(err)
	}
	event := outbox.Event{ID: "ready", Topic: "invoice.queued", Body: []byte(`{}`)}
	locator := table.Action{Key: table.Key{PK: "tenant", SK: "app#ready"}, Put: map[string]any{}}
	err = client.StageWithOptions(ctx, "tenant#invoice", []byte(`{"status":"queued"}`), 0, event, WriteOptions{Additional: []table.Action{locator}})
	fmt.Println(err)
	// Output: <nil>
}

func ExampleClient_ApplyOnceWithOptions() {
	ctx := context.Background()
	client, err := New(tabletest.New(recordKey))
	if err != nil {
		panic(err)
	}
	counter := table.Action{Key: table.Key{PK: "tenant", SK: "app#total"}, Add: map[string]int64{"Version": 1}}
	opts := WriteOptions{Additional: []table.Action{counter}}
	for range 2 {
		applied, err := client.ApplyOnceWithOptions(ctx, "tenant#invoice", "worker", "queued", []byte(`{}`), []byte(`{"status":"processed"}`), 0, opts)
		fmt.Println(applied, err)
	}
	// Output:
	// true <nil>
	// false <nil>
}
