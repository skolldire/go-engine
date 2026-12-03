package otlpgrpc

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	metricpb "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	tracepb "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/grpc"
)

func TestExporters(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Endpoint = "http://localhost:4317"
	traces, err := NewTrace(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := traces.Shutdown(t.Context()); err != nil {
		t.Error(err)
	}
	metrics, err := NewMetrics(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := metrics.Shutdown(t.Context()); err != nil {
		t.Error(err)
	}
	cfg.Endpoint = "http://user:secret@example.com"
	if _, err := NewTrace(t.Context(), cfg); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("got %v", err)
	}
}

func FuzzConfig(f *testing.F) {
	f.Add("https://localhost", int64(time.Second))
	f.Add("!", int64(0))
	f.Fuzz(func(t *testing.T, endpoint string, timeout int64) {
		err := (Config{Endpoint: endpoint, Timeout: time.Duration(timeout)}).Validate()
		if err != nil && !errors.Is(err, ErrInvalidConfig) {
			t.Fatalf("got %v", err)
		}
	})
}

type traceCollector struct {
	tracepb.UnimplementedTraceServiceServer
	requests chan<- struct{}
}

func (c traceCollector) Export(_ context.Context, _ *tracepb.ExportTraceServiceRequest) (*tracepb.ExportTraceServiceResponse, error) {
	c.requests <- struct{}{}
	return &tracepb.ExportTraceServiceResponse{}, nil
}

type metricCollector struct {
	metricpb.UnimplementedMetricsServiceServer
	requests chan<- struct{}
}

func (c metricCollector) Export(_ context.Context, _ *metricpb.ExportMetricsServiceRequest) (*metricpb.ExportMetricsServiceResponse, error) {
	c.requests <- struct{}{}
	return &metricpb.ExportMetricsServiceResponse{}, nil
}

func TestCollector(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	collector := grpc.NewServer()
	tracesReceived, metricsReceived := make(chan struct{}, 1), make(chan struct{}, 1)
	tracepb.RegisterTraceServiceServer(collector, traceCollector{requests: tracesReceived})
	metricpb.RegisterMetricsServiceServer(collector, metricCollector{requests: metricsReceived})
	done := make(chan error, 1)
	go func() { done <- collector.Serve(listener) }()
	defer func() {
		collector.Stop()
		if err := <-done; err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			t.Error(err)
		}
	}()

	cfg := DefaultConfig()
	cfg.Endpoint = "http://" + listener.Addr().String()
	traces, err := NewTrace(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	tp := sdktrace.NewTracerProvider(sdktrace.WithSyncer(traces))
	defer func() {
		if err := tp.Shutdown(t.Context()); err != nil {
			t.Error(err)
		}
	}()
	_, span := tp.Tracer("test").Start(t.Context(), "test")
	span.End()

	metrics, err := NewMetrics(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := metrics.Shutdown(t.Context()); err != nil {
			t.Error(err)
		}
	}()
	if err := metrics.Export(t.Context(), &metricdata.ResourceMetrics{}); err != nil {
		t.Fatal(err)
	}
	for name, requests := range map[string]chan struct{}{"traces": tracesReceived, "metrics": metricsReceived} {
		select {
		case <-requests:
		default:
			t.Errorf("collector never received %s", name)
		}
	}
}
