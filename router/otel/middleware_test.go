package otel

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.opentelemetry.io/otel/metric/noop"
	"go.opentelemetry.io/otel/propagation"
	tracenoop "go.opentelemetry.io/otel/trace/noop"
)

func TestMiddleware(t *testing.T) {
	deps := Dependencies{
		TracerProvider: tracenoop.NewTracerProvider(),
		MeterProvider:  noop.NewMeterProvider(),
		Propagator:     propagation.Baggage{},
	}
	wrap, err := New(DefaultConfig(), deps)
	if err != nil {
		t.Fatal(err)
	}
	h := wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Method; got != http.MethodGet {
			t.Errorf("got method %q", got)
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusAccepted {
		t.Fatalf("got status %d", w.Code)
	}
	if _, err := New(DefaultConfig(), Dependencies{}); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("got %v, want ErrInvalidConfig", err)
	}
}

func FuzzConfig(f *testing.F) {
	f.Add("HTTP")
	f.Add(" ")
	f.Fuzz(func(t *testing.T, operation string) {
		err := (Config{Operation: operation}).Validate()
		if err != nil && !errors.Is(err, ErrInvalidConfig) {
			t.Fatalf("unexpected validation error: %v", err)
		}
	})
}
