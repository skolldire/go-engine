package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/eventbridge"
	"github.com/skolldire/go-engine/aws/scheduler"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
	"github.com/skolldire/go-engine/presets/httpapi"
	"github.com/skolldire/go-engine/validation"
)

const (
	orderEventsPath    = "/orders/events"
	orderRemindersPath = "/orders/reminders"
	orderEventType     = "order.created"
)

type deliveryHandler struct {
	events    eventbridge.Publisher
	reminders scheduler.Scheduler
	validate  validation.Validator
}

func openDelivery(snapshot *config.Snapshot, session *core.Session, eventsName, remindersName string, validator validation.Validator) (deliveryHandler, error) {
	eventsConfig := eventbridge.DefaultConfig()
	if err := engine.DecodeInstance(snapshot, "aws.eventbridge", eventsName, &eventsConfig); err != nil {
		return deliveryHandler{}, err
	}
	events, err := eventbridge.New(session, eventsConfig, eventbridge.Dependencies{})
	if err != nil {
		return deliveryHandler{}, err
	}
	remindersConfig := scheduler.DefaultConfig()
	if err := engine.DecodeInstance(snapshot, "aws.scheduler", remindersName, &remindersConfig); err != nil {
		return deliveryHandler{}, err
	}
	reminders, err := scheduler.New(session, remindersConfig, scheduler.Dependencies{})
	if err != nil {
		return deliveryHandler{}, err
	}
	return deliveryHandler{events: events, reminders: reminders, validate: validator}, nil
}

func (h deliveryHandler) routes() []httpapi.Route {
	return []httpapi.Route{
		{Method: http.MethodPost, Pattern: orderEventsPath, Handler: http.HandlerFunc(h.publish)},
		{Method: http.MethodPost, Pattern: orderRemindersPath, Handler: http.HandlerFunc(h.schedule)},
	}
}

func (h deliveryHandler) publish(w http.ResponseWriter, r *http.Request) {
	order, err := decodeOrder(w, r, h.validate)
	if err != nil {
		http.Error(w, "invalid order", http.StatusBadRequest)
		return
	}
	id, err := h.events.Publish(r.Context(), orderEventType, order)
	if err != nil {
		http.Error(w, "could not publish order event", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(struct {
		EventID string `json:"event_id"`
	}{id})
}

type reminderRequest struct {
	Name  string     `json:"name" validate:"required"`
	When  time.Time  `json:"when"`
	Order orderInput `json:"order"`
}

func (h deliveryHandler) schedule(w http.ResponseWriter, r *http.Request) {
	var request reminderRequest
	if err := decodeRequest(w, r, h.validate, &request); err != nil {
		http.Error(w, "invalid reminder", http.StatusBadRequest)
		return
	}
	id, err := h.reminders.Schedule(r.Context(), request.Name, request.When, request.Order)
	switch {
	case errors.Is(err, core.ErrInvalidInput):
		http.Error(w, "invalid reminder name or time", http.StatusBadRequest)
		return
	case err != nil:
		http.Error(w, "could not schedule reminder", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(struct {
		ScheduleID string `json:"schedule_id"`
	}{id})
}
