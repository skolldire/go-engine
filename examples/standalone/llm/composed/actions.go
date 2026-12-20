package main

import (
	"context"
	"errors"
	"time"

	"github.com/skolldire/go-engine/llm"
)

// action identifies one business intent. Its stable ID survives regenerated
// model calls. Never use the model's tool_call_id as authorization.
type action struct{ tenant, actor, operation, tool, version string }
type approval struct {
	key       action
	arguments string
	expires   time.Time
}

type journal interface {
	// Claim must atomically bind key to arguments, rejecting conflicting reuse.
	claim(context.Context, action, string) (fresh bool, confirmed bool, err error)
	confirm(context.Context, action) error
}

type destination interface {
	send(context.Context, action, int) error
	confirmed(context.Context, action) (bool, error)
}

func dispatch(ctx context.Context, now time.Time, approved approval, key action, call llm.ToolCall, tool llm.Tool, log journal, remote destination) error {
	if key.tenant == "" || key.actor == "" || key.operation == "" || key.version == "" || key.tool != call.Name || key != approved.key || !now.Before(approved.expires) || approved.arguments != string(call.Arguments) {
		return errors.New("approval required")
	}
	args, err := llm.DecodeToolArguments[struct{ ID int }](tool, call)
	if err != nil {
		return err
	}
	if args.ID <= 0 {
		return llm.ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	fresh, confirmed, err := log.claim(ctx, key, approved.arguments)
	if err != nil || confirmed {
		return err
	}
	if fresh {
		if err := remote.send(ctx, key, args.ID); err != nil {
			return err
		}
	} else {
		ok, err := remote.confirmed(ctx, key)
		if err != nil {
			return err
		}
		if !ok {
			return errors.New("external outcome requires reconciliation")
		}
	}
	return log.confirm(ctx, key)
}
