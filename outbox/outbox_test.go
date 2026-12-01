package outbox

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"
)

func config() Config {
	cfg := DefaultConfig()
	cfg.BatchSize, cfg.MaxAttempts, cfg.MaxEventBytes = 1, 2, 1024
	cfg.LeaseDuration, cfg.LeaseMargin = time.Minute, time.Second
	cfg.PublishTimeout, cfg.AckTimeout = time.Second, time.Second
	return cfg
}

func TestLeaseBudget(t *testing.T) {
	cfg := config()
	cfg.LeaseDuration = 3 * time.Second
	if err := cfg.Validate(); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("equal budget: %v", err)
	}
	cfg.LeaseDuration++
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	cfg.BatchSize = math.MaxInt
	cfg.LeaseDuration = math.MaxInt64
	if err := cfg.Validate(); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("overflow budget: %v", err)
	}
}

type dispatchStore struct {
	item    Leased
	lease   time.Duration
	outcome string
	failure error
}

func (s *dispatchStore) Claim(context.Context, int) ([]Leased, error) {
	if s.outcome != "" {
		return nil, errors.New("dispatch fixture stop")
	}
	return []Leased{s.item}, nil
}
func (s *dispatchStore) Ack(context.Context, string) error { s.outcome = "ack"; return nil }
func (s *dispatchStore) Fail(_ context.Context, _ string, err error, _ time.Time) error {
	s.outcome = "fail"
	s.failure = err
	return nil
}
func (s *dispatchStore) Park(_ context.Context, _ string, err error) error {
	s.outcome = "park"
	s.failure = err
	return nil
}
func (s *dispatchStore) LeaseDuration() time.Duration { return s.lease }

type appendFunc func(context.Context, Event) error

func (f appendFunc) Append(ctx context.Context, event Event) error { return f(ctx, event) }

func TestAppendJSON(t *testing.T) {
	event := Event{ID: "order-42", Topic: "order.created"}
	calls := 0
	writeErr := errors.New("transaction failed")
	writer := appendFunc(func(_ context.Context, got Event) error {
		calls++
		if got.ID != event.ID || got.Topic != event.Topic || got.ContentType != "application/json" || string(got.Body) != `{"id":"42"}` {
			t.Fatalf("unexpected event: %+v", got)
		}
		return writeErr
	})
	if err := AppendJSON(t.Context(), writer, event, map[string]string{"id": "42"}); !errors.Is(err, writeErr) {
		t.Fatal(err)
	}
	if err := AppendJSON(t.Context(), writer, event, make(chan int)); !errors.Is(err, ErrInvalidEvent) {
		t.Fatal(err)
	}
	if calls != 1 || event.Body != nil || event.ContentType != "" {
		t.Fatal("unexpected write or mutation of event metadata")
	}
}

func TestDispatchOutcome(t *testing.T) {
	cases := []struct {
		name       string
		attempt    int
		publishErr error
		cancel     bool
		outcome    string
		calls      int
	}{
		{"success", 1, nil, false, "ack", 1},
		{"retry", 1, ErrPublishUnknown, false, "fail", 1},
		{"budget exhausted", 2, ErrPublishUnknown, false, "park", 1},
		{"expired lease used last attempt", 3, nil, false, "park", 0},
		{"no acknowledgement after cancellation", 1, nil, true, "", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			cfg := config()
			store := &dispatchStore{lease: cfg.LeaseDuration, item: Leased{Token: "token", Attempt: tc.attempt, Event: Event{ID: "id", Topic: "topic"}}}
			calls := 0
			err := Dispatch(ctx, cfg, Dependencies{
				Store: store,
				Publisher: PublisherFunc(func(ctx context.Context, _ Event) error {
					deadline, ok := ctx.Deadline()
					if !ok || time.Until(deadline) > cfg.PublishTimeout {
						t.Fatal("publish deadline missing")
					}
					calls++
					if tc.cancel {
						cancel()
					}
					return tc.publishErr
				}),
				NextAttempt: func(int, error) (time.Time, bool) { return time.Now().Add(time.Minute), false },
			})
			if store.outcome != tc.outcome || calls != tc.calls {
				t.Fatalf("outcome=%s calls=%d err=%v", store.outcome, calls, err)
			}
			if tc.cancel && (!errors.Is(err, context.Canceled) || !errors.Is(err, ErrPublishUnknown)) {
				t.Fatalf("cancel error: %v", err)
			}
		})
	}
}

func FuzzOutboxEvent(f *testing.F) {
	f.Add("event", "topic", []byte("body"), "trace", "value", int64(64))
	f.Fuzz(func(t *testing.T, id, topic string, body []byte, key, value string, limit int64) {
		event := Event{ID: id, Topic: topic, Body: body, Headers: map[string]string{key: value}}
		if err := event.Validate(limit); err == nil && int64(len(body)+len(key)+len(value)) > limit {
			t.Fatal("size limit ignored")
		}
	})
}
