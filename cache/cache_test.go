package cache

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type testStore struct {
	mu    sync.Mutex
	value string
	found bool
	ttl   time.Duration
}

func (s *testStore) Get(context.Context, string) (string, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.value, s.found, nil
}

func (s *testStore) Put(_ context.Context, _ string, value string, ttl time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.value, s.found, s.ttl = value, true, ttl
	return nil
}

func TestCacheCoalescesMisses(t *testing.T) {
	cfg := DefaultConfig()
	store := new(testStore)
	cache, err := New(cfg, Dependencies[string]{Store: store})
	if err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	var group sync.WaitGroup
	started, release := make(chan struct{}), make(chan struct{})
	load := func(ctx context.Context) (string, error) {
		if calls.Add(1) == 1 {
			close(started)
		}
		select {
		case <-release:
			return "value", nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	canceled := make(chan error, 1)
	group.Go(func() {
		_, err := cache.GetOrLoad(ctx, "one", load)
		canceled <- err
	})
	<-started
	for range 12 {
		group.Go(func() {
			if value, err := cache.GetOrLoad(t.Context(), "one", load); err != nil || value != "value" {
				t.Errorf("cache result: %q, %v", value, err)
			}
		})
	}
	cancel()
	if err := <-canceled; !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled caller got %v", err)
	}
	close(release)
	group.Wait()
	if calls.Load() != 1 || store.ttl != cfg.TTL {
		t.Fatalf("loads=%d ttl=%v", calls.Load(), store.ttl)
	}
}

func FuzzConfig(f *testing.F) {
	f.Add(int64(time.Second), int64(time.Minute))
	f.Add(int64(0), int64(-1))
	f.Fuzz(func(t *testing.T, ttl, timeout int64) {
		err := (Config{TTL: time.Duration(ttl), LoadTimeout: time.Duration(timeout)}).Validate()
		if (err == nil) != (ttl > 0 && timeout > 0) {
			t.Fatalf("invalid validation result %v", err)
		}
	})
}
