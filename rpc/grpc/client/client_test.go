package client

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

type waitingHealth struct {
	grpc_health_v1.UnimplementedHealthServer
}

func (waitingHealth) Check(ctx context.Context, _ *grpc_health_v1.HealthCheckRequest) (*grpc_health_v1.HealthCheckResponse, error) {
	<-ctx.Done()
	return nil, status.FromContextError(ctx.Err()).Err()
}

func TestReadyAndCallTimeout(t *testing.T) {
	listener := bufconn.Listen(1 << 20)
	srv := grpc.NewServer()
	grpc_health_v1.RegisterHealthServer(srv, waitingHealth{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = srv.Serve(listener)
	}()
	t.Cleanup(func() {
		srv.Stop()
		<-done
	})
	cfg := DefaultConfig()
	cfg.Target = "passthrough:///local"
	cfg.TLS.Mode = "insecure"
	cfg.WaitForReady = true
	cfg.CallTimeout = 100 * time.Millisecond
	deps := Dependencies{Options: []grpc.DialOption{grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
		return listener.DialContext(ctx)
	})}}
	c, err := Open(t.Context(), cfg, deps)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	if c.Connection() == nil {
		t.Fatal("missing native connection")
	}
	err = c.Invoke(t.Context(), grpc_health_v1.Health_Check_FullMethodName,
		&grpc_health_v1.HealthCheckRequest{}, &grpc_health_v1.HealthCheckResponse{})
	if status.Code(err) != codes.DeadlineExceeded {
		t.Fatalf("call timeout: %v", err)
	}
}

func TestReadinessTimeoutClosesConnection(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Target = "passthrough:///never-ready"
	cfg.TLS.Mode = "insecure"
	cfg.WaitForReady = true
	cfg.ConnectTimeout = 50 * time.Millisecond
	dialDone := make(chan struct{})
	c, err := Open(t.Context(), cfg, Dependencies{Options: []grpc.DialOption{grpc.WithContextDialer(
		func(ctx context.Context, _ string) (net.Conn, error) {
			<-ctx.Done()
			close(dialDone)
			return nil, ctx.Err()
		})}})
	if c != nil || !errors.Is(err, ErrTimeoutConnect) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Open = %v, %v", c, err)
	}
	select {
	case <-dialDone:
	case <-time.After(time.Second):
		t.Fatal("readiness timeout did not cancel the native dial")
	}
}

func FuzzConfig(f *testing.F) {
	f.Add("localhost:50051", "verify", 1, 1)
	f.Add("dns:///service:443", "insecure", 0, 1)
	f.Fuzz(func(t *testing.T, target, mode string, recv, send int) {
		cfg := DefaultConfig()
		cfg.Target, cfg.TLS.Mode = target, mode
		cfg.MaxRecvBytes, cfg.MaxSendBytes = recv, send
		if err := cfg.Validate(); err != nil && !errors.Is(err, ErrInvalidConfig) {
			t.Fatal(err)
		}
	})
}
