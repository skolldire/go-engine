package durable

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/skolldire/go-engine/aws/table"
	"github.com/skolldire/go-engine/outbox"
)

type relayStore struct {
	row     Record
	failACK bool
}

func (s *relayStore) Get(context.Context, table.Key) (Record, error) {
	return Record{}, errors.New("unexpected read")
}
func (s *relayStore) QueryPage(context.Context, any, table.PageOptions) (table.Page[Record], error) {
	if s.row.SK == "" {
		return table.Page[Record]{}, nil
	}
	return table.Page[Record]{Items: []Record{s.row}}, nil
}
func (s *relayStore) TransactionConditional(_ context.Context, _ string, writes ...table.ConditionalWrite[Record]) error {
	if len(writes) == 2 && writes[0].Put != nil && writes[1].Put != nil {
		s.row = *writes[1].Put
		return nil
	}
	if len(writes) != 1 || writes[0].Delete == nil {
		return errors.New("unexpected write")
	}
	if s.failACK {
		s.failACK = false
		return errors.New("acknowledgement unavailable")
	}
	s.row = Record{}
	return nil
}

func TestDispatchReplaysAfterLostACK(t *testing.T) {
	store := &relayStore{failACK: true}
	client, err := New(store)
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	if err := client.Stage(ctx, "receipt", []byte(`{"processed":false}`), 0, outbox.Event{ID: "event-1", Topic: "receipt.ready", Body: []byte(`{}`)}, ""); err != nil {
		t.Fatal(err)
	}
	publishes := 0
	publisher := outbox.PublisherFunc(func(_ context.Context, event outbox.Event) error {
		if event.ID != "event-1" {
			t.Error(event.ID)
		}
		publishes++
		return nil
	})
	if _, err := client.DispatchPage(ctx, "receipt", "", 1, publisher); err == nil || publishes != 1 {
		t.Fatal(publishes, err)
	}
	if _, err := client.DispatchPage(ctx, "receipt", "", 1, publisher); err != nil || publishes != 2 {
		t.Fatal(publishes, err)
	}
	if _, err := client.DispatchPage(ctx, "receipt", "", 1, publisher); err != nil || publishes != 2 {
		t.Fatal(publishes, err)
	}
}

func FuzzState(f *testing.F) {
	f.Add("id", []byte(`{}`))
	f.Fuzz(func(t *testing.T, id string, data []byte) { _, _ = stateWrite(id, data, 0) })
}

func TestApplyOnceKeyFitsDynamoDB(t *testing.T) {
	store := &relayStore{}
	client, err := New(store)
	if err != nil {
		t.Fatal(err)
	}
	id := strings.Repeat("\x00", 256)
	applied, err := client.ApplyOnce(t.Context(), "receipt", id, id, []byte(`{}`), []byte(`{}`), 0)
	if err != nil || !applied {
		t.Fatal(applied, err)
	}
	if size := len(store.row.SK); size != len("inbox#")+64 {
		t.Fatalf("inbox sort key is %d bytes", size)
	}
}

func ExampleNew() {
	_, err := New(&relayStore{})
	fmt.Println(err)
	// Output: <nil>
}
