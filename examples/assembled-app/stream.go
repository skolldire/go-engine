package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/kinesis"
	"github.com/skolldire/go-engine/presets/httpapi"
	"github.com/skolldire/go-engine/validation"
)

type orderStream struct {
	client     *kinesis.Client
	validator  validation.Validator
	mu         sync.RWMutex
	projection map[string]orderInput
}

func (s *orderStream) run(ctx context.Context) error {
	return kinesis.Consume(ctx, s.client, nil, func(_ context.Context, record kinesis.Record[orderInput]) error {
		s.apply(record)
		return nil
	})
}

func (s *orderStream) apply(record kinesis.Record[orderInput]) {
	s.mu.Lock()
	s.projection[record.Key] = record.Value
	s.mu.Unlock()
}

func (s *orderStream) routes() []httpapi.Route {
	return []httpapi.Route{
		{Method: http.MethodPost, Pattern: "/orders/stream/{id}/changes", Handler: http.HandlerFunc(s.publish)},
		{Method: http.MethodGet, Pattern: "/orders/stream/{id}/projection", Handler: http.HandlerFunc(s.get)},
	}
}

func (s *orderStream) publish(w http.ResponseWriter, r *http.Request) {
	order, err := decodeOrder(w, r, s.validator)
	if err != nil {
		http.Error(w, "invalid order", http.StatusBadRequest)
		return
	}
	var after []kinesis.Position
	if previous := r.Header.Get("Kinesis-After"); previous != "" {
		after = append(after, kinesis.Position{Sequence: previous})
	}
	position, err := kinesis.PublishJSON(r.Context(), s.client, r.PathValue("id"), order, after...)
	switch {
	case errors.Is(err, core.ErrInvalidInput):
		http.Error(w, "invalid stream record", http.StatusBadRequest)
		return
	case err != nil:
		http.Error(w, "could not publish order change", http.StatusBadGateway)
		return
	}
	w.Header().Set("Kinesis-Sequence", position.Sequence)
	w.WriteHeader(http.StatusAccepted)
}

func (s *orderStream) get(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	order, ok := s.projection[r.PathValue("id")]
	s.mu.RUnlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(order)
}
