package routes

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/skolldire/go-engine/aws/core"
)

func TestCalculate(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "fixture")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "fixture-secret")
	t.Setenv("AWS_SESSION_TOKEN", "")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var req struct {
			Origin, Destination   []float64
			LegAdditionalFeatures []string
			TravelMode            string
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			w.WriteHeader(400)
			return
		}
		if r.URL.Path != "/v2/routes" || !slices.Equal(req.Origin, []float64{-122.335, 47.61}) ||
			!slices.Equal(req.Destination, []float64{-122.3493, 47.6204}) || req.TravelMode != "Car" || !slices.Contains(req.LegAdditionalFeatures, "Summary") {
			t.Errorf("unexpected request %+v", req)
		}
		fmt.Fprint(w, `{"Routes":[{"Summary":{"Distance":2234,"Duration":403}}]}`)
	}))
	defer server.Close()
	ctx := t.Context()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	origin := Position{Latitude: 47.61, Longitude: -122.335}
	client, err := New(session, Config{Origin: &origin}, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	origin.Latitude = 0
	req := Request{Destination: Position{Latitude: 47.6204, Longitude: -122.3493}}
	estimate, err := client.Calculate(ctx, req)
	if err != nil || estimate != (Estimate{DistanceMeters: 2234, DurationSeconds: 403}) {
		t.Fatalf("estimate %+v (%v)", estimate, err)
	}
	req.Destination.Latitude = math.NaN()
	if _, err := client.Calculate(ctx, req); !errors.Is(err, core.ErrInvalidInput) {
		t.Fatalf("invalid coordinates: %v", err)
	}
}

func FuzzValidate(f *testing.F) {
	f.Add("Car", 47.61, -122.335)
	f.Fuzz(func(t *testing.T, mode string, lat, lon float64) {
		_ = (Config{TravelMode: TravelMode(mode), Origin: &Position{Latitude: lat, Longitude: lon}}).Validate()
	})
}
