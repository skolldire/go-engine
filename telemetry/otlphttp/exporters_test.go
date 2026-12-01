package otlphttp

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func TestExporters(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Endpoint = "http://localhost:4318"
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

func TestCollector(t *testing.T) {
	received := make(chan string, 2)
	collector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("X-Tenant") != "demo" {
			t.Errorf("unexpected collector request: %s %q", r.Method, r.Header.Get("X-Tenant"))
		}
		w.Header().Set("Content-Type", "application/x-protobuf")
		w.WriteHeader(http.StatusOK)
		received <- r.URL.Path
	}))
	defer collector.Close()
	cfg := DefaultConfig()
	cfg.Endpoint = collector.URL + "/collector"
	cfg.Headers = map[string]string{"X-Tenant": "demo"}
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
	for _, want := range []string{"/collector/v1/traces", "/collector/v1/metrics"} {
		select {
		case path := <-received:
			if path != want {
				t.Errorf("got path %q, want %q", path, want)
			}
		default:
			t.Errorf("collector never received %s", want)
		}
	}
}
