package redis

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"testing"
	"time"
)

func TestRedisService(t *testing.T) {
	addr := os.Getenv("GO_ENGINE_TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("GO_ENGINE_TEST_REDIS_ADDR is unset")
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatal(err)
	}
	cfg := DefaultConfig()
	cfg.Host, cfg.TLS.Enabled = host, false
	cfg.Port, err = strconv.Atoi(port)
	if err != nil {
		t.Fatal(err)
	}
	c, err := Open(t.Context(), cfg, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	if err := c.Ping(t.Context()); err != nil {
		t.Fatal(err)
	}
	key := fmt.Sprintf("go-engine:l14:%d", time.Now().UnixNano())
	if err := c.Native().Set(t.Context(), key, "ready", time.Minute).Err(); err != nil {
		t.Fatal(err)
	}
	if got, err := c.Native().Get(t.Context(), key).Result(); err != nil || got != "ready" {
		t.Fatalf("unexpected Redis roundtrip: %q, %v", got, err)
	}
}
