package scheduler

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/skolldire/go-engine/aws/core"
)

func TestAtExpressionUTC(t *testing.T) {
	zone := time.FixedZone("UTC-5", -5*60*60)
	when := time.Date(2026, 12, 1, 11, 0, 5, 1, zone)
	if got := atExpression(when); got != "at(2026-12-01T16:00:06)" {
		t.Fatal(got)
	}
}

func TestInvalidArguments(t *testing.T) {
	cfg := Config{QueueARN: "arn:aws:sqs:us-east-1:123456789012:orders", RoleARN: "arn:aws:iam::123456789012:role/orders"}
	session, err := core.Load(t.Context(), core.Config{Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	client, err := New(session, cfg, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(time.Minute)
	for _, input := range []struct {
		name string
		when time.Time
		data any
	}{
		{"invalid/name", future, nil}, {"valid", time.Time{}, nil},
		{"valid", future, make(chan int)}, {"valid", future, strings.Repeat("a", maxPayloadBytes)},
	} {
		if id, err := client.Schedule(t.Context(), input.name, input.when, input.data); id != "" || !errors.Is(err, core.ErrInvalidInput) {
			t.Fatalf("invalid request accepted: id=%q err=%v", id, err)
		}
	}
	if err := client.Cancel(t.Context(), "invalid/name"); !errors.Is(err, core.ErrInvalidInput) {
		t.Fatal(err)
	}
}

func FuzzConfig(f *testing.F) {
	f.Add("arn:aws:sqs:us-east-1:123456789012:jobs", "arn:aws:iam::123456789012:role/jobs", "default")
	f.Add("", "", "bad/group")
	f.Fuzz(func(t *testing.T, queue, role, group string) {
		cfg := Config{QueueARN: queue, RoleARN: role, Group: group}
		if err := cfg.Validate(); err != nil && !errors.Is(err, core.ErrInvalidInput) {
			t.Fatal(err)
		}
	})
}
