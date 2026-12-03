package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/skolldire/go-engine/router"
	routerotel "github.com/skolldire/go-engine/router/otel"
	"go.opentelemetry.io/otel/metric/noop"
	"go.opentelemetry.io/otel/propagation"
	tracenoop "go.opentelemetry.io/otel/trace/noop"
)

func main() {
	wrap, err := routerotel.New(routerotel.DefaultConfig(), routerotel.Dependencies{
		TracerProvider: tracenoop.NewTracerProvider(),
		MeterProvider:  noop.NewMeterProvider(),
		Propagator:     propagation.TraceContext{},
	})
	if err != nil {
		panic(err)
	}
	mux, err := router.New(router.Config{AllowedHosts: []string{"example.com"}})
	if err != nil {
		panic(err)
	}
	if err := mux.Use(wrap); err != nil {
		panic(err)
	}
	if err := mux.Handle(http.MethodGet, "", "/", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})); err != nil {
		panic(err)
	}
	if err := mux.Freeze(); err != nil {
		panic(err)
	}
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))
	fmt.Println(response.Code)
}
