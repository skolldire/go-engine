package eventbridge

import (
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/eventbridge"
	"github.com/aws/aws-sdk-go-v2/service/eventbridge/types"
	"github.com/skolldire/go-engine/aws/core"
)

func TestPublishResponse(t *testing.T) {
	tests := []struct {
		name   string
		result sdk.PutEventsOutput
		want   error
	}{
		{"accepted", sdk.PutEventsOutput{Entries: []types.PutEventsResultEntry{{EventId: aws.String("event-1")}}}, nil},
		{"rejected", sdk.PutEventsOutput{FailedEntryCount: 1, Entries: []types.PutEventsResultEntry{{ErrorCode: aws.String("InternalFailure")}}}, ErrRejected},
		{"missing", sdk.PutEventsOutput{}, ErrUnexpectedResponse},
		{"blank ID", sdk.PutEventsOutput{Entries: []types.PutEventsResultEntry{{}}}, ErrUnexpectedResponse},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			id, err := eventID(&test.result)
			if !errors.Is(err, test.want) || err == nil && id != "event-1" {
				t.Fatalf("got id %q and error %v", id, err)
			}
		})
	}
}

func TestPublishRejectsInvalidPayloadBeforeRequest(t *testing.T) {
	session, err := core.Load(t.Context(), core.Config{Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	client, err := New(session, Config{Bus: "orders", Source: "app", MaxEventBytes: 8}, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []any{nil, "data", []int{1}, map[string]string{"id": "large"}, make(chan int)} {
		if id, err := client.Publish(t.Context(), "order.created", value); id != "" || !errors.Is(err, core.ErrInvalidInput) {
			t.Fatalf("invalid payload accepted: %q %v", id, err)
		}
	}
}

func FuzzConfig(f *testing.F) {
	f.Add("orders", "orders.api", 1024)
	f.Add("arn:aws:events", "", -1)
	f.Fuzz(func(t *testing.T, bus, source string, limit int) {
		cfg := Config{Bus: bus, Source: source, MaxEventBytes: limit}
		if err := cfg.Validate(); err != nil && !errors.Is(err, core.ErrInvalidInput) {
			t.Fatal(err)
		}
	})
}

func TestDetailPropagationValidation(t *testing.T) {
	if _, err := injectDetail([]byte(`{"_go_engine_headers":"business data"}`), map[string]string{"traceparent": "parent"}); !errors.Is(err, core.ErrInvalidInput) {
		t.Fatalf("reserved field error = %v", err)
	}

	type detail struct{ Quantity int }
	_, value, err := DecodeDetail[detail](t.Context(), []byte(`{"quantity":3}`), nil)
	if err != nil || value.Quantity != 3 {
		t.Fatalf("plain detail = %+v, %v", value, err)
	}
	if _, _, err := DecodeDetail[detail](t.Context(), []byte(`{"_go_engine_headers":{"traceparent":42}}`), nil); !errors.Is(err, core.ErrInvalidInput) {
		t.Fatalf("malformed carrier error = %v", err)
	}
}

func FuzzDecodeDetail(f *testing.F) {
	f.Add([]byte(`{"quantity":3}`))
	f.Add([]byte(`{"quantity":3,"_go_engine_headers":{"traceparent":"parent"}}`))
	f.Fuzz(func(t *testing.T, detail []byte) {
		_, _, _ = DecodeDetail[struct{ Quantity int }](t.Context(), detail, nil)
	})
}
