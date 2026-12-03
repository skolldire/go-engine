// Package stepfunctionstest contains an in-memory workflow for application tests.
package stepfunctionstest

import (
	"context"
	"encoding/json"
	"strconv"
	"sync"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/stepfunctions"
)

// Workflow stores executions and evaluates the supplied handler on Start.
type Workflow struct {
	handler func(json.RawMessage) stepfunctions.Execution
	mu      sync.Mutex
	next    int
	runs    map[stepfunctions.ExecutionID]stepfunctions.Execution
}

var _ stepfunctions.Workflow = (*Workflow)(nil)

// New constructs a workflow that uses the supplied handler to produce results.
func New(handler func(json.RawMessage) stepfunctions.Execution) *Workflow {
	return &Workflow{handler: handler, runs: make(map[stepfunctions.ExecutionID]stepfunctions.Execution)}
}

// Start records an execution and runs the handler synchronously.
func (w *Workflow) Start(ctx context.Context, name string, input any) (stepfunctions.ExecutionID, error) {
	if ctx == nil || w.handler == nil {
		return "", core.ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	body, err := json.Marshal(input)
	if err != nil {
		return "", err
	}
	w.mu.Lock()
	if name == "" {
		w.next++
		name = "auto:" + strconv.Itoa(w.next)
	}
	id := stepfunctions.ExecutionID(name)
	if _, exists := w.runs[id]; exists {
		w.mu.Unlock()
		return "", core.ErrAlreadyExists
	}
	w.runs[id] = stepfunctions.Execution{Status: stepfunctions.Running}
	w.mu.Unlock()

	run := w.handler(body)
	run.Output = append(json.RawMessage(nil), run.Output...)
	w.mu.Lock()
	w.runs[id] = run
	w.mu.Unlock()
	return id, nil
}

// Describe returns an independent copy of the execution snapshot.
func (w *Workflow) Describe(ctx context.Context, id stepfunctions.ExecutionID) (stepfunctions.Execution, error) {
	if ctx == nil {
		return stepfunctions.Execution{}, core.ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return stepfunctions.Execution{}, err
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	run, exists := w.runs[id]
	if !exists {
		return stepfunctions.Execution{}, core.ErrNotFound
	}
	run.Output = append(json.RawMessage(nil), run.Output...)
	return run, nil
}
