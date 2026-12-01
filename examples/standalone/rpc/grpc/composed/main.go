package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/skolldire/go-engine/rpc/grpc/client"
	"github.com/skolldire/go-engine/rpc/grpc/server"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := run(ctx); err != nil {
		slog.Error("gRPC example failed", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) (err error) {
	cfg := server.DefaultConfig()
	cfg.Listen = "127.0.0.1:0"
	cfg.TLS.Mode = "insecure" // loopback demonstration
	srv, err := server.New(cfg, server.Dependencies{})
	if err != nil {
		return err
	}
	if err := srv.Register(func(s *grpc.Server) {
		healthpb.RegisterHealthServer(s, health.NewServer())
	}); err != nil {
		return err
	}
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ctx) }()
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for srv.Address() == "" {
		select {
		case err := <-served:
			return err
		case <-ctx.Done():
			return errors.Join(ctx.Err(), srv.Shutdown(context.WithoutCancel(ctx)), <-served)
		case <-ticker.C:
		}
	}
	defer func() {
		err = errors.Join(err, srv.Shutdown(context.WithoutCancel(ctx)), <-served)
	}()
	dial := client.DefaultConfig()
	dial.Target = srv.Address()
	dial.TLS.Mode = "insecure"
	dial.WaitForReady = true
	c, err := client.Open(ctx, dial, client.Dependencies{})
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, c.Close()) }()
	var result healthpb.HealthCheckResponse
	if err := c.Invoke(ctx, healthpb.Health_Check_FullMethodName, &healthpb.HealthCheckRequest{}, &result); err != nil {
		return err
	}
	fmt.Println("gRPC health:", result.Status)
	return nil
}
