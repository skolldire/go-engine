package main

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	sdk "github.com/aws/aws-sdk-go-v2/service/georoutes"
	"github.com/aws/aws-sdk-go-v2/service/georoutes/types"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/location/places"
	"github.com/skolldire/go-engine/aws/location/routes"
)

func checkDeliveryEstimate(t *testing.T, ctx context.Context, session *core.Session, request func(method, path, body string) (int, http.Header, string)) {
	t.Helper()
	status, _, body := request(http.MethodPost, "/addresses/geocode", `{"address":"400 Broad St, Seattle"}`)
	var matches []places.Place
	if err := json.Unmarshal([]byte(body), &matches); status != http.StatusOK || err != nil || len(matches) != 1 {
		t.Fatalf("geocode destination: HTTP %d %s (%v)", status, body, err)
	}
	service := sdk.NewFromConfig(session.Raw())
	const path = "/deliveries/estimate"
	estimate := func(position places.Position) routes.Estimate {
		t.Helper()
		body, err := json.Marshal(position)
		if err != nil {
			t.Fatal(err)
		}
		status, _, response := request(http.MethodPost, path, string(body))
		var got routes.Estimate
		if err := json.Unmarshal([]byte(response), &got); status != http.StatusOK || err != nil || got.DistanceMeters <= 0 || got.DurationSeconds <= 0 {
			t.Fatalf("delivery estimate: HTTP %d %s (%v)", status, response, err)
		}
		native, err := service.CalculateRoutes(ctx, &sdk.CalculateRoutesInput{
			Origin: []float64{-122.335, 47.61}, Destination: []float64{position.Longitude, position.Latitude},
			TravelMode: types.RouteTravelModeCar, LegGeometryFormat: types.GeometryFormatSimple,
			LegAdditionalFeatures: []types.RouteLegAdditionalFeature{types.RouteLegAdditionalFeatureSummary},
		})
		if err != nil || len(native.Routes) == 0 || native.Routes[0].Summary == nil {
			t.Fatalf("direct CalculateRoutes: %+v (%v)", native, err)
		}
		want := native.Routes[0].Summary
		if got.DistanceMeters != want.Distance || got.DurationSeconds != want.Duration {
			t.Fatalf("HTTP estimate %+v, emulator summary %+v", got, want)
		}
		return got
	}
	first := estimate(matches[0].Position)
	second := estimate(places.Position{Latitude: 47.6065, Longitude: -122.3325})
	if first.DistanceMeters == second.DistanceMeters || first.DurationSeconds == second.DurationSeconds {
		t.Fatalf("different destinations returned identical metrics: %+v and %+v", first, second)
	}
	t.Logf("geocoded destination: %d meters, %d seconds", first.DistanceMeters, first.DurationSeconds)
	for _, invalid := range []string{`{"latitude":91,"longitude":0}`, `{"longitude":-122.3493}`} {
		if status, _, _ := request(http.MethodPost, path, invalid); status != http.StatusBadRequest {
			t.Fatalf("invalid destination %s: HTTP %d", invalid, status)
		}
	}
}
