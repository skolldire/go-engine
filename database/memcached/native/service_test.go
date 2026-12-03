package memcached

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/bradfitz/gomemcache/memcache"
)

func TestMemcachedService(t *testing.T) {
	addr := os.Getenv("GO_ENGINE_TEST_MEMCACHED_ADDR")
	if addr == "" {
		t.Skip("GO_ENGINE_TEST_MEMCACHED_ADDR is unset")
	}
	cfg := DefaultConfig()
	cfg.Servers = []string{addr}
	c, err := Open(t.Context(), cfg, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	if err := c.Ping(t.Context()); err != nil {
		t.Fatal(err)
	}
	key := fmt.Sprintf("go-engine:l14:%d", time.Now().UnixNano())
	if err := c.Native().Set(&memcache.Item{Key: key, Value: []byte("ready"), Expiration: 60}); err != nil {
		t.Fatal(err)
	}
	if got, err := c.Native().Get(key); err != nil || string(got.Value) != "ready" {
		t.Fatalf("unexpected Memcached roundtrip: %v, %v", got, err)
	}
}
