package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/location/places"
	"github.com/skolldire/go-engine/config"
	placesprovider "github.com/skolldire/go-engine/engine/providers/aws/location/places"
	"github.com/skolldire/go-engine/presets/httpapi"
	"github.com/skolldire/go-engine/validation"
)

type deliveryPlaces struct {
	client    *places.Client
	validator validation.Validator
}

func openDeliveryPlaceRoutes(ctx context.Context, settings *config.Snapshot, session *core.Session, profile string, validator validation.Validator) ([]httpapi.Route, error) {
	if profile == "" {
		return nil, nil
	}
	client, err := placesprovider.Open(ctx, settings, session, placesprovider.Config{Instance: profile}, places.Dependencies{})
	if err != nil {
		return nil, err
	}
	handler := deliveryPlaces{client: client, validator: validator}
	return []httpapi.Route{
		{Method: http.MethodPost, Pattern: "/addresses/geocode", Handler: http.HandlerFunc(handler.geocode)},
		{Method: http.MethodPost, Pattern: "/addresses/reverse-geocode", Handler: http.HandlerFunc(handler.reverse)},
	}, nil
}

func (h deliveryPlaces) geocode(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Address string `json:"address" validate:"required,max=200"`
		Country string `json:"country" validate:"omitempty,min=2,max=3"`
	}
	if err := decodeRequest(w, r, h.validator, &input); err != nil {
		http.Error(w, "invalid address query", http.StatusBadRequest)
		return
	}
	query := places.GeocodeQuery{Text: input.Address}
	if input.Country != "" {
		query.Countries = []string{input.Country}
	}
	matches, err := h.client.Geocode(r.Context(), query)
	writePlaceResults(w, matches, err)
}

func (h deliveryPlaces) reverse(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Latitude  *float64 `json:"latitude"`
		Longitude *float64 `json:"longitude"`
	}
	if err := decodeRequest(w, r, h.validator, &input); err != nil || input.Latitude == nil || input.Longitude == nil {
		http.Error(w, "latitude and longitude are required", http.StatusBadRequest)
		return
	}
	matches, err := h.client.ReverseGeocode(r.Context(), places.Position{Latitude: *input.Latitude, Longitude: *input.Longitude})
	writePlaceResults(w, matches, err)
}

func writePlaceResults(w http.ResponseWriter, matches []places.Place, err error) {
	if errors.Is(err, core.ErrInvalidInput) {
		http.Error(w, "invalid geocoding request", http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, "geocoding unavailable", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(matches)
}
