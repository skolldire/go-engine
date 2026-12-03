package main

import (
	"encoding/json"
	"math"
	"net/http"
	"testing"

	"github.com/skolldire/go-engine/aws/location/places"
)

func checkDeliveryPlaces(t *testing.T, request func(method, path, body string) (int, http.Header, string)) {
	t.Helper()
	const forward = "/addresses/geocode"
	const reverse = "/addresses/reverse-geocode"
	query := func(path, body string) []places.Place {
		t.Helper()
		status, _, payload := request(http.MethodPost, path, body)
		var matches []places.Place
		if err := json.Unmarshal([]byte(payload), &matches); status != http.StatusOK || err != nil || matches == nil {
			t.Fatalf("%s: HTTP %d %s (%v)", path, status, payload, err)
		}
		return matches
	}
	matches := query(forward, `{"address":"400 Broad St, Seattle"}`)
	if len(matches) != 1 {
		t.Fatalf("forward results: %+v", matches)
	}
	candidate := matches[0]
	address := candidate.Address
	if candidate.ID == "" || address.Country != "USA" || address.Locality != "Seattle" || address.Street != "Broad St" || address.Number != "400" || address.PostalCode != "98109" ||
		math.Abs(candidate.Position.Latitude-47.6204) > 0.00001 || math.Abs(candidate.Position.Longitude-(-122.3493)) > 0.00001 {
		t.Fatalf("unexpected Seattle candidate: %+v", candidate)
	}
	if excluded := query(forward, `{"address":"400 Broad St, Seattle","country":"JPN"}`); len(excluded) != 0 {
		t.Fatalf("country filter returned excluded address: %+v", excluded)
	}
	coordinates, err := json.Marshal(candidate.Position)
	if err != nil {
		t.Fatal(err)
	}
	matches = query(reverse, string(coordinates))
	if len(matches) != 1 || matches[0].Address.Locality != "Seattle" || matches[0].Address.Country != "USA" {
		t.Fatalf("unexpected reverse results: %+v", matches)
	}
	for _, invalid := range []string{`{"latitude":91,"longitude":0}`, `{"latitude":47.6204}`} {
		if status, _, _ := request(http.MethodPost, reverse, invalid); status != http.StatusBadRequest {
			t.Fatalf("invalid coordinates %s: HTTP %d", invalid, status)
		}
	}
}
