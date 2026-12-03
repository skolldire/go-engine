package server

import (
	"context"
	"errors"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health/grpc_health_v1"
)

func TestShutdownBeforeServe(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Listen = "127.0.0.1:0"
	cfg.TLS.Mode = "insecure"
	srv, err := New(cfg, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	if err := srv.Shutdown(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := srv.Register(func(*grpc.Server) {}); !errors.Is(err, ErrServerStopped) {
		t.Fatalf("Register after shutdown: %v", err)
	}
	if err := srv.Serve(t.Context()); !errors.Is(err, ErrServerStopped) {
		t.Fatalf("Serve after shutdown: %v", err)
	}
}

func TestBoundedShutdown(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Listen = "127.0.0.1:0"
	cfg.TLS.Mode = "insecure"
	cfg.ShutdownTimeout = time.Second

	// Two callers must share the drain while observing independent deadlines.
	srv, err := New(cfg, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{})
	release := make(chan struct{})
	t.Cleanup(func() {
		select {
		case <-release:
		default:
			close(release)
		}
	})
	served := holdRPC(t, srv, t.Context(), started, release)
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("handler did not start")
	}

	patient := make(chan error, 1)
	go func() { patient <- srv.Shutdown(t.Context()) }()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Millisecond)
	defer cancel()
	if err := srv.Shutdown(ctx); !errors.Is(err, ErrForcedShutdown) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("short deadline: %v", err)
	}
	select {
	case err := <-served:
		if !errors.Is(err, ErrForcedShutdown) {
			t.Fatalf("Serve after forced shutdown: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Serve did not observe forced shutdown")
	}
	select {
	case err := <-patient:
		t.Fatalf("patient caller returned while handler still running: %v", err)
	default:
	}
	close(release)
	select {
	case err := <-patient:
		if !errors.Is(err, ErrForcedShutdown) || errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("patient caller: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("patient caller did not observe forced shutdown")
	}
}

func holdRPC(t *testing.T, srv *Server, ctx context.Context, started chan struct{}, release <-chan struct{}) <-chan error {
	t.Helper()
	if err := srv.Register(func(native *grpc.Server) {
		native.RegisterService(&grpc.ServiceDesc{
			ServiceName: "test.Holder",
			HandlerType: (*interface{})(nil),
			Methods: []grpc.MethodDesc{{MethodName: "Block", Handler: func(_ any, _ context.Context, decode func(any) error, _ grpc.UnaryServerInterceptor) (any, error) {
				if err := decode(new(grpc_health_v1.HealthCheckRequest)); err != nil {
					return nil, err
				}
				close(started)
				<-release
				return &grpc_health_v1.HealthCheckResponse{}, nil
			}}},
		}, struct{}{})
	}); err != nil {
		t.Fatal(err)
	}
	served := startServer(t, srv, ctx)
	conn, err := grpc.NewClient(srv.Address(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	go func() {
		_ = conn.Invoke(t.Context(), "/test.Holder/Block", &grpc_health_v1.HealthCheckRequest{}, &grpc_health_v1.HealthCheckResponse{})
	}()
	return served
}

func TestCanceledServeHasBoundedDrain(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Listen = "127.0.0.1:0"
	cfg.TLS.Mode = "insecure"
	cfg.ShutdownTimeout = 30 * time.Millisecond
	srv, err := New(cfg, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	started, release := make(chan struct{}), make(chan struct{})
	defer close(release)
	served := holdRPC(t, srv, ctx, started, release)
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("handler did not start")
	}
	cancel()
	select {
	case err := <-served:
		if !errors.Is(err, ErrForcedShutdown) || !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("canceled Serve: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Serve cancellation did not bound the drain")
	}
}

func startServer(t *testing.T, srv *Server, serveCtx context.Context) <-chan error {
	t.Helper()
	served := make(chan error, 1)
	go func() { served <- srv.Serve(serveCtx) }()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for srv.Address() == "" {
		select {
		case err := <-served:
			t.Fatalf("Serve: %v", err)
		case <-ctx.Done():
			t.Fatal("server did not bind")
		case <-ticker.C:
		}
	}

	return served
}
