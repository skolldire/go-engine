package redis_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	redis "github.com/redis/go-redis/v9"
	redislimit "github.com/skolldire/go-engine/ratelimit/redis"
)

func TestRedisService(t *testing.T) {
	addr := os.Getenv("GO_ENGINE_TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("GO_ENGINE_TEST_REDIS_ADDR is unset")
	}
	cfg := redislimit.Config{Namespace: fmt.Sprintf("test:%d", time.Now().UnixNano()), RefillInterval: time.Hour, Burst: 5}
	first := newLimiter(t, addr, cfg)
	second := newLimiter(t, addr, cfg)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	const requests = 32
	start := make(chan struct{})
	decisions := make(chan redislimit.Decision, requests)
	errs := make(chan error, requests)
	var workers sync.WaitGroup
	for i := range requests {
		client := first
		if i%2 == 1 {
			client = second
		}
		workers.Go(func() {
			<-start
			decision, err := client.Allow(ctx, "tenant-a", 1)
			decisions <- decision
			errs <- err
		})
	}
	close(start)
	workers.Wait()
	close(decisions)
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	admitted := 0
	for decision := range decisions {
		if decision.Allowed {
			admitted++
		} else if decision.RetryAfter <= 0 || decision.RetryAfter > cfg.RefillInterval {
			t.Fatalf("invalid wait for denied admission: %+v", decision)
		}
	}
	if admitted != cfg.Burst {
		t.Fatalf("combined admissions = %d, want %d", admitted, cfg.Burst)
	}
	expectAdmission(t, ctx, second, "tenant-b", cfg.Burst, true)
	expectAdmission(t, ctx, first, "tenant-b", 1, false)
	expectAdmission(t, ctx, second, "tenant-a", 1, false)

	cfg.RefillInterval = 25 * time.Millisecond
	cfg.Namespace += ":refill"
	cfg.Burst = 2
	refill := newLimiter(t, addr, cfg)
	expectAdmission(t, ctx, refill, "tenant-a", 2, true)
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			decision, err := refill.Allow(ctx, "tenant-a", 2)
			if err != nil {
				t.Fatal(err)
			}
			if decision.Allowed {
				return
			}
		case <-timer.C:
			t.Fatal("bucket did not refill")
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
}

func newLimiter(t *testing.T, addr string, cfg redislimit.Config) *redislimit.Limiter {
	t.Helper()
	client := redis.NewClient(&redis.Options{Addr: addr, MaxRetries: -1})
	t.Cleanup(func() {
		if err := client.Close(); err != nil {
			t.Error(err)
		}
	})
	limiter, err := redislimit.New(cfg, redislimit.Dependencies{Client: client})
	if err != nil {
		t.Fatal(err)
	}
	return limiter
}

func expectAdmission(t *testing.T, ctx context.Context, limiter *redislimit.Limiter, key string, cost int, allowed bool) {
	t.Helper()
	decision, err := limiter.Allow(ctx, key, cost)
	if err != nil || decision.Allowed != allowed {
		t.Fatalf("%q: decision = %+v, err = %v, want Allowed=%v", key, decision, err, allowed)
	}
}

func TestValidationAndRedisError(t *testing.T) {
	cfg := redislimit.DefaultConfig()
	if _, err := redislimit.New(cfg, redislimit.Dependencies{}); !errors.Is(err, redislimit.ErrInvalidConfig) {
		t.Fatalf("missing Redis client: %v", err)
	}
	client := redis.NewClient(&redis.Options{Addr: "unused"})
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	limiter, err := redislimit.New(cfg, redislimit.Dependencies{Client: client})
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range []struct {
		key  string
		cost int
	}{{"", 1}, {"tenant", 0}, {"tenant", cfg.Burst + 1}} {
		if _, err := limiter.Allow(t.Context(), args.key, args.cost); !errors.Is(err, redislimit.ErrInvalidCall) {
			t.Fatalf("invalid args %+v: %v", args, err)
		}
	}
	if decision, err := limiter.Allow(t.Context(), "tenant", 1); decision.Allowed || !errors.Is(err, redis.ErrClosed) {
		t.Fatalf("closed Redis client: decision = %+v, err = %v", decision, err)
	}
}

func FuzzConfig(f *testing.F) {
	f.Add("tenant", int64(time.Second), 5)
	f.Add("", int64(0), -1)
	f.Fuzz(func(t *testing.T, namespace string, interval int64, burst int) {
		cfg := redislimit.Config{Namespace: namespace, RefillInterval: time.Duration(interval), Burst: burst}
		if err := cfg.Validate(); err != nil && !errors.Is(err, redislimit.ErrInvalidConfig) {
			t.Fatal(err)
		}
	})
}
