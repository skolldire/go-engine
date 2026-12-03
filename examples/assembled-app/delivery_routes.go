package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/location/routes"
	"github.com/skolldire/go-engine/config"
	routesprovider "github.com/skolldire/go-engine/engine/providers/aws/location/routes"
	"github.com/skolldire/go-engine/presets/httpapi"
	"github.com/skolldire/go-engine/validation"
)

func openDeliveryEstimate(ctx context.Context, settings *config.Snapshot, session *core.Session, profile string, validator validation.Validator) ([]httpapi.Route, error) {
	if profile == "" {
		return nil, nil
	}
	client, err := routesprovider.Open(ctx, settings, session, routesprovider.Config{Instance: profile}, routes.Dependencies{})
	if err != nil {
		return nil, err
	}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Latitude  *float64 `json:"latitude"`
			Longitude *float64 `json:"longitude"`
		}
		if err := decodeRequest(w, r, validator, &input); err != nil || input.Latitude == nil || input.Longitude == nil {
			http.Error(w, "destination latitude and longitude are required", http.StatusBadRequest)
			return
		}
		estimate, err := client.Calculate(r.Context(), routes.Request{
			Destination: routes.Position{Latitude: *input.Latitude, Longitude: *input.Longitude},
		})
		switch {
		case errors.Is(err, core.ErrInvalidInput):
			http.Error(w, "invalid destination", http.StatusBadRequest)
		case errors.Is(err, core.ErrNotFound):
			http.Error(w, "no route found", http.StatusNotFound)
		case err != nil:
			http.Error(w, "delivery estimate unavailable", http.StatusBadGateway)
		default:
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(estimate)
		}
	})
	return []httpapi.Route{{Method: http.MethodPost, Pattern: "/deliveries/estimate", Handler: handler}}, nil
}
