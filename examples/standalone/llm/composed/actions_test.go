package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/skolldire/go-engine/llm"
)

type record struct {
	pending        string
	complete       bool
	sends, queries int
}

func (r *record) claim(_ context.Context, _ action, args string) (bool, bool, error) {
	if r.pending == "" {
		r.pending = args
		return true, false, nil
	}
	if r.pending != args {
		return false, false, errors.New("intent conflict")
	}
	return false, r.complete, nil
}
func (r *record) confirm(context.Context, action) error {
	if r.queries == 0 {
		return errors.New("interrupted before commit")
	}
	r.complete = true
	return nil
}
func (r *record) send(context.Context, action, int) error { r.sends++; return nil }
func (r *record) confirmed(context.Context, action) (bool, error) {
	r.queries++
	return r.sends == 1, nil
}

func TestReconcileAction(t *testing.T) {
	key := action{"tenant", "actor", "intent", "submit", "v1"}
	now := time.Unix(1000, 0)
	call := llm.ToolCall{ID: "turn1", Name: "submit", Arguments: []byte(`{"ID":7}`)}
	tool := llm.Tool{Name: "submit", Schema: []byte(`{"type":"object","required":["ID"],"properties":{"ID":{"type":"integer"}}}`)}
	a := approval{key, string(call.Arguments), now.Add(time.Hour)}
	r := new(record)
	run := func() error { return dispatch(t.Context(), now, a, key, call, tool, r, r) }
	if run() == nil || r.complete || r.sends != 1 {
		t.Fatal("expected uncommitted effect")
	}
	call.ID = "turn2"
	if err := run(); err != nil {
		t.Fatal(err)
	}
	if run() != nil || !r.complete || r.sends != 1 || r.queries != 1 {
		t.Fatal("duplicate effect")
	}
	call.Arguments = []byte(`{"ID":8}`)
	if run() == nil {
		t.Fatal("stale approval")
	}
	a.arguments = string(call.Arguments)
	if run() == nil || r.sends != 1 {
		t.Fatal("conflicting intent")
	}
}
