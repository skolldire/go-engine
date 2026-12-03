package redis

import (
	"errors"
	"testing"
	"time"

	native "github.com/redis/go-redis/v9"
)

func TestApplyExpiry(t *testing.T) {
	server, err := Open(DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(server.Close)
	client := native.NewClient(&native.Options{Addr: server.Addr()})
	t.Cleanup(func() {
		if err := client.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := server.Set("key", "value"); err != nil {
		t.Fatal(err)
	}
	if result, err := client.Get(t.Context(), "key").Result(); err != nil || result != "value" {
		t.Fatal(result, err)
	}
	if err := client.Expire(t.Context(), "key", time.Minute).Err(); err != nil {
		t.Fatal(err)
	}
	server.FastForward(time.Minute)
	if err := client.Get(t.Context(), "key").Err(); !errors.Is(err, native.Nil) {
		t.Fatal(err)
	}
}

func FuzzConfig(f *testing.F) {
	f.Add("127.0.0.1:0")
	f.Add("0.0.0.0:0")
	f.Fuzz(func(t *testing.T, address string) {
		err := (Config{Address: address}).Validate()
		if err != nil && !errors.Is(err, ErrInvalidConfig) {
			t.Fatal(err)
		}
	})
}
