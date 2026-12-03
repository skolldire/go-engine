package appconfig

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

type policy struct {
	Required *bool `json:"require_approval"`
}

func validate(p policy) error {
	if p.Required == nil {
		return errors.New("require_approval is required")
	}
	return nil
}

func TestRejectInvalidUpdateAndKeepOwnedSnapshot(t *testing.T) {
	client := Client[policy]{validate: validate}
	if err := client.update([]byte(`{"require_approval":true}`)); err != nil {
		t.Fatal(err)
	}
	snapshot, err := client.Current()
	if err != nil {
		t.Fatal(err)
	}
	*snapshot.Required = false
	for _, invalid := range []string{`null`, `{}`, `{"require_approval":"false"}`, `{"require_approval":false,"extra":1}`, `{"require_approval":false} {}`} {
		if err := client.update([]byte(invalid)); !errors.Is(err, ErrInvalidPayload) {
			t.Fatalf("accepted %s: %v", invalid, err)
		}
		snapshot, err := client.Current()
		if err != nil || !*snapshot.Required {
			t.Fatal("snapshot changed after rejection")
		}
	}
}

func FuzzDecode(f *testing.F) {
	f.Add([]byte(`{"require_approval":true}`))
	f.Add([]byte(`{"require_approval":null}`))
	f.Fuzz(func(t *testing.T, body []byte) {
		value, err := decode(body, validate)
		if err == nil && value.Required == nil {
			t.Fatal("accepted missing value")
		}
	})
}

func TestRunStopsWhileWaitingForNextPoll(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := Client[policy]{nextPoll: time.Now().Add(time.Minute)}
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		done := make(chan error, 1)
		go func() { done <- client.Run(ctx) }()
		synctest.Wait()
		if err := client.Run(ctx); !errors.Is(err, ErrAlreadyRunning) {
			t.Fatalf("second poller: %v", err)
		}
		cancel()
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	})
}
