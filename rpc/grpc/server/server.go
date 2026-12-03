package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync"

	"github.com/skolldire/go-engine/rpc/grpc/internal/transport"
	"google.golang.org/grpc"
)

var (
	// ErrForcedShutdown reports that the drain deadline expired and connections were cut.
	ErrForcedShutdown = errors.New("gRPC server shutdown was forced")
	// ErrServerStopped reports that the server has begun shutdown and cannot be started again.
	ErrServerStopped = errors.New("gRPC server is stopped")
	// ErrAlreadyStarted reports that Serve already bound a listener.
	ErrAlreadyStarted = errors.New("gRPC server is already started")
	// ErrNilContext identifies a missing caller context.
	ErrNilContext = errors.New("gRPC server context is nil")
)

// Server owns a single-use gRPC server and coordinates graceful and forced shutdown.
type Server struct {
	native *grpc.Server
	config Config

	mu         sync.Mutex
	address    string
	bindCancel context.CancelFunc
	stopping   bool
	drained    chan struct{}
	forced     chan struct{}
}

// New configures a server without binding a listener.
func New(cfg Config, deps Dependencies) (*Server, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	creds, err := transport.TLSConfig(cfg.TLS).Credentials(true)
	if err != nil {
		return nil, fmt.Errorf("gRPC server transport: %w", err)
	}
	options := append([]grpc.ServerOption(nil), deps.Options...)
	options = append(options, grpc.Creds(creds), grpc.MaxConcurrentStreams(cfg.MaxConcurrentStreams),
		grpc.MaxRecvMsgSize(cfg.MaxRecvBytes), grpc.MaxSendMsgSize(cfg.MaxSendBytes))
	return &Server{
		native: grpc.NewServer(options...), config: cfg,
		drained: make(chan struct{}), forced: make(chan struct{}),
	}, nil
}

// Register runs a generated service registration before Serve. The callback
// should only register services on the supplied native server.
func (s *Server) Register(register func(*grpc.Server)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.canStart(); err != nil {
		return err
	}
	if register == nil {
		return errors.New("gRPC server registration callback is nil")
	}
	register(s.native)
	return nil
}

// Address returns the bound listener address, or an empty string before a successful bind.
func (s *Server) Address() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.address
}

// Serve binds and serves until shutdown or listener failure. A canceled context starts
// a fresh bounded drain, and a forced shutdown is reported even if a handler keeps running.
func (s *Server) Serve(ctx context.Context) error {
	if ctx == nil {
		return ErrNilContext
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	listener, err := s.listen(ctx)
	if err != nil {
		return err
	}
	served := make(chan error, 1)
	go func() { served <- s.native.Serve(listener) }()
	select {
	case <-ctx.Done():
		return s.Shutdown(context.WithoutCancel(ctx))
	case <-s.forced:
		return ErrForcedShutdown
	case err := <-served:
		if errors.Is(err, grpc.ErrServerStopped) {
			err = nil
		}
		return errors.Join(err, s.Shutdown(context.WithoutCancel(ctx)))
	}
}

func (s *Server) listen(ctx context.Context) (net.Listener, error) {
	s.mu.Lock()
	if err := s.canStart(); err != nil {
		s.mu.Unlock()
		return nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	s.bindCancel = cancel
	s.mu.Unlock()
	defer cancel()

	var lc net.ListenConfig
	listener, err := lc.Listen(ctx, "tcp", s.config.Listen)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.bindCancel = nil
	if s.stopping {
		if listener != nil {
			_ = listener.Close()
		}
		return nil, ErrServerStopped
	}
	if err != nil {
		return nil, fmt.Errorf("gRPC server listen: %w", err)
	}
	s.address = listener.Addr().String()
	return listener, nil
}

// canStart requires the lifecycle lock.
func (s *Server) canStart() error {
	if s.stopping {
		return ErrServerStopped
	}
	if s.address != "" || s.bindCancel != nil {
		return ErrAlreadyStarted
	}
	return nil
}

// Shutdown shares one drain. Each caller gets its own deadline, capped by the
// configured timeout. A forced shutdown interrupts transports and reports
// ErrForcedShutdown without waiting indefinitely for handlers.
func (s *Server) Shutdown(ctx context.Context) error {
	if ctx == nil {
		return ErrNilContext
	}
	ctx, cancel := context.WithTimeout(ctx, s.config.ShutdownTimeout)
	defer cancel()

	s.mu.Lock()
	if !s.stopping {
		s.stopping = true
		if s.bindCancel != nil {
			s.bindCancel()
		}
		go s.drain()
	}
	s.mu.Unlock()

	select {
	case <-s.drained:
		return s.drainResult()
	case <-ctx.Done():
		s.mu.Lock()
		defer s.mu.Unlock()
		select {
		case <-s.drained:
			return s.drainResult()
		default:
		}
		select {
		case <-s.forced:
		default:
			close(s.forced)
			// Native options can make Stop wait for user handlers.
			// Keep the caller's deadline independent of native shutdown.
			go s.native.Stop()
		}
		return errors.Join(ErrForcedShutdown, ctx.Err())
	}
}

func (s *Server) drain() {
	s.native.GracefulStop()
	s.mu.Lock()
	close(s.drained)
	s.mu.Unlock()
}

func (s *Server) drainResult() error {
	select {
	case <-s.forced:
		return ErrForcedShutdown
	default:
		return nil
	}
}
