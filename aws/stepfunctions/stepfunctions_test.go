package stepfunctions

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/skolldire/go-engine/aws/core"
)

func TestResult(t *testing.T) {
	type result struct{ Total int }
	for _, test := range []struct {
		name string
		run  Execution
		want error
	}{
		{"success", Execution{Status: Succeeded, Output: json.RawMessage(`{"total":42}`)}, nil},
		{"running", Execution{Status: Running}, ErrPending},
		{"pending redrive", Execution{Status: PendingRedrive}, ErrPending},
		{"failed", Execution{Status: Failed, FailureCode: "Rejected"}, ErrExecutionFailed},
		{"timeout", Execution{Status: TimedOut}, ErrExecutionFailed},
		{"aborted", Execution{Status: Aborted}, ErrExecutionFailed},
		{"wrong type", Execution{Status: Succeeded, Output: json.RawMessage(`{"total":"42"}`)}, ErrInvalidResult},
		{"unknown state", Execution{}, ErrInvalidResult},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := Result[result](test.run)
			if !errors.Is(err, test.want) || err == nil && got.Total != 42 || err != nil && got != (result{}) {
				t.Fatalf("result %+v, error %v", got, err)
			}
		})
	}
}

func TestRejectsInvalidInput(t *testing.T) {
	session, err := core.Load(t.Context(), core.Config{Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	client, err := New(session, Config{StateMachineARN: "arn:aws:states:us-east-1:123456789012:stateMachine:Orders:PROD"}, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range []struct {
		name string
		body any
	}{
		{"invalid name", nil}, {"", make(chan int)}, {"", strings.Repeat("x", maxJSONBytes)},
	} {
		if id, err := client.Start(t.Context(), input.name, input.body); id != "" || !errors.Is(err, core.ErrInvalidInput) {
			t.Fatalf("start output %q, error %v", id, err)
		}
	}
	if _, err := client.Describe(t.Context(), "arn:aws:states:us-east-1:123456789012:execution:Different:attempt"); !errors.Is(err, core.ErrInvalidInput) {
		t.Fatal(err)
	}
	if !client.owns("arn:aws:states:us-east-1:123456789012:execution:Orders:attempt") {
		t.Fatal("qualified workflow rejected its execution ID")
	}
}

func FuzzConfig(f *testing.F) {
	f.Add("arn:aws:states:us-east-1:123456789012:stateMachine:Orders")
	f.Add("orders")
	f.Fuzz(func(t *testing.T, value string) {
		cfg := Config{StateMachineARN: value}
		if err := cfg.Validate(); err != nil && !errors.Is(err, core.ErrInvalidInput) {
			t.Fatal(err)
		}
	})
}
