package main

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"testing"

	"github.com/skolldire/go-engine/llm"
)

type evaluationCase struct{ input, expected string }
type evaluation struct {
	model, prompt, schema, corpus string
	repeats                       int
}
type scores struct {
	valid, correct, total int
	mean, deviation       float64
}

// Use the same held-out cases and rubric for every candidate. Never log
// model output or input. Surface transport errors separately from quality.
func (e evaluation) run(ctx context.Context, p llm.Provider, cases []evaluationCase) (scores, error) {
	var result scores
	if e.model == "" || e.prompt == "" || e.schema == "" || e.corpus == "" || e.repeats < 1 || len(cases) == 0 {
		return result, errors.New("missing evaluation metadata or cases")
	}
	for i := 1; i <= e.repeats; i++ {
		hits := 0
		for _, c := range cases {
			if err := ctx.Err(); err != nil {
				return result, err
			}
			reply, err := llm.ConverseJSON(ctx, p, llm.Request[Reply]{
				Input: llm.Input{System: e.prompt, Prompt: c.input, Schema: json.RawMessage(e.schema)},
				Validate: func(v Reply) error {
					if v.Category == "" {
						return llm.ErrInvalidResponse
					}
					return nil
				},
			})
			if err != nil && !errors.Is(err, llm.ErrInvalidResponse) {
				return result, err
			}
			result.total++
			if err == nil {
				result.valid++
				if reply.Category == c.expected {
					hits++
					result.correct++
				}
			}
		}
		rate := float64(hits) / float64(len(cases))
		delta := rate - result.mean
		result.mean += delta / float64(i)
		result.deviation += delta * (rate - result.mean)
	}
	result.deviation = math.Sqrt(result.deviation / float64(e.repeats))
	return result, nil
}
func TestPairedEvaluation(t *testing.T) {
	cases := []evaluationCase{{"Refund missing", "billing"}, {"Login failed", "access"}}
	for _, id := range []string{"A", "B"} {
		e := evaluation{id, "Classify the ticket", `{"type":"object","required":["category"]}`, "held-out-v1", 2}
		calls := 0
		provider := llm.ProviderFunc(func(context.Context, llm.Input) (json.RawMessage, error) {
			calls++
			if calls%2 == 1 {
				return []byte(`{"category":"billing"}`), nil
			}
			if id == "B" && calls == 4 {
				return []byte(`{"category":"billing"}`), nil
			}
			return []byte(`{"category":"access"}`), nil
		})
		got, err := e.run(t.Context(), provider, cases)
		want := scores{4, 4, 4, 1, 0}
		if id == "B" {
			want = scores{4, 3, 4, .75, .25}
		}
		if err != nil || got != want {
			t.Fatal(got, err)
		}
	}
}
