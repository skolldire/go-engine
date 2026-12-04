package llm

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
)

func TestConverseJSON(t *testing.T) {
	type reply struct{ Label string }
	check := errors.New("invalid label")
	req := Request[reply]{
		Input: Input{Prompt: "Classify a ticket", Schema: json.RawMessage(`{"type":"object"}`)},
		Validate: func(r reply) error {
			if r.Label != "billing" {
				return check
			}
			return nil
		},
	}
	for _, tc := range []struct {
		result string
		want   error
	}{
		{`{"Label":"billing"}`, nil},
		{`{"Label":"billing","extra":true}`, ErrInvalidResponse},
		{`{"Label":"billing"}{}`, ErrInvalidResponse},
		{`{"Label":"unknown"}`, check},
		{`null`, ErrInvalidResponse},
	} {
		provider := ProviderFunc(func(_ context.Context, input Input) (json.RawMessage, error) {
			if input.Prompt != req.Prompt {
				t.Fatalf("prompt = %q", input.Prompt)
			}
			return json.RawMessage(tc.result), nil
		})
		result, err := ConverseJSON(t.Context(), provider, req)
		if !errors.Is(err, tc.want) || (tc.want == nil && result.Label != "billing") ||
			(tc.want != nil && result != (reply{})) {
			t.Fatalf("response %s: result=%+v err=%v", tc.result, result, err)
		}
	}
	req.Validate = nil
	if _, err := ConverseJSON(t.Context(), ProviderFunc(func(context.Context, Input) (json.RawMessage, error) {
		t.Fatal("invalid request reached provider")
		return nil, nil
	}), req); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("missing validator: %v", err)
	}
}

func FuzzConverseJSON(f *testing.F) {
	f.Add(`{"Label":"billing"}`)
	f.Add(`null`)
	type reply struct{ Label string }
	req := Request[reply]{
		Input: Input{Prompt: "Classify", Schema: json.RawMessage(`{"type":"object"}`)},
		Validate: func(r reply) error {
			if r.Label != "billing" {
				return ErrInvalidResponse
			}
			return nil
		},
	}
	f.Fuzz(func(t *testing.T, raw string) {
		value, err := ConverseJSON(t.Context(), ProviderFunc(func(context.Context, Input) (json.RawMessage, error) {
			return json.RawMessage(raw), nil
		}), req)
		if err == nil && value.Label != "billing" {
			t.Fatalf("invalid result: %+v", value)
		}
	})
}

func TestToolsValidateModelArgumentsAgainstSchema(t *testing.T) {
	in := TurnRequest{Tools: []Tool{{Name: "lookup", Schema: []byte(`{"type":"object","properties":{"id":{"type":"integer"}},"required":["id"],"additionalProperties":false}`)}}}
	for _, tc := range []struct {
		args string
		ok   bool
	}{{`{"id":1}`, true}, {`{"id":"1"}`, false}, {`{"id":1,"tenant":"forged"}`, false}, {`{}`, false}} {
		err := in.ValidateToolCalls([]ToolCall{{ID: "id-1", Name: "lookup", Arguments: []byte(tc.args)}})
		if (err == nil) != tc.ok {
			t.Fatal(tc.args, err)
		}
	}
}
