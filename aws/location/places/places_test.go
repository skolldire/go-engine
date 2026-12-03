package places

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

func TestGeocodeAndReverseGeocode(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "fixture")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "fixture-secret")
	t.Setenv("AWS_SESSION_TOKEN", "")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var req struct {
			QueryText     string
			QueryPosition []float64
			Filter        struct{ IncludeCountries []string }
			MaxResults    int
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			w.WriteHeader(400)
			return
		}
		if req.MaxResults != 2 {
			t.Errorf("unexpected result limit %d", req.MaxResults)
		}
		switch r.URL.Path {
		case "/v2/geocode":
			if req.QueryText != "400 Broad St, Seattle" {
				t.Errorf("query %q", req.QueryText)
			}
			if slices.Equal(req.Filter.IncludeCountries, []string{"JPN"}) {
				fmt.Fprint(w, `{"ResultItems":[]}`)
				return
			}
			if !slices.Equal(req.Filter.IncludeCountries, []string{"USA"}) {
				t.Errorf("country filter %v", req.Filter.IncludeCountries)
			}
		case "/v2/reverse-geocode":
			if !slices.Equal(req.QueryPosition, []float64{-122.3493, 47.6204}) {
				t.Errorf("coordinate order %v", req.QueryPosition)
			}
		default:
			t.Error("unexpected operation")
			w.WriteHeader(400)
			return
		}
		fmt.Fprint(w, `{"ResultItems":[{"PlaceId":"place-1","Title":"400 Broad St","Position":[-122.3493,47.6204],"Address":{"Locality":"Seattle","Street":"Broad St","AddressNumber":"400","PostalCode":"98109","Country":{"Code3":"USA"},"Region":{"Code":"WA"}}}]}`)
	}))
	defer server.Close()
	ctx := t.Context()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	countries := []string{"USA"}
	client, err := New(session, Config{Countries: countries, MaxResults: 2}, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	countries[0] = "JPN"
	hits, err := client.Geocode(ctx, GeocodeQuery{Text: " 400 Broad St, Seattle "})
	expected := Position{Latitude: 47.6204, Longitude: -122.3493}
	if err != nil || len(hits) != 1 || hits[0].Position != expected || hits[0].Address.Country != "USA" || hits[0].Address.PostalCode != "98109" {
		t.Fatalf("forward %+v %v", hits, err)
	}
	reverse, err := client.ReverseGeocode(ctx, hits[0].Position)
	if err != nil || len(reverse) != 1 || reverse[0].Address.Locality != "Seattle" {
		t.Fatalf("reverse %+v %v", reverse, err)
	}
	none, err := client.Geocode(ctx, GeocodeQuery{Text: "400 Broad St, Seattle", Countries: []string{"JPN"}})
	if err != nil || none == nil || len(none) != 0 {
		t.Fatalf("country mismatch %+v %v", none, err)
	}
	if _, err := client.ReverseGeocode(ctx, Position{Latitude: math.NaN()}); !errors.Is(err, core.ErrInvalidInput) {
		t.Fatalf("invalid latitude: %v", err)
	}
}
func FuzzValidate(f *testing.F) {
	f.Add("USA", 47.6, -122.3)
	f.Fuzz(func(t *testing.T, country string, lat, lon float64) {
		_ = (Config{Countries: []string{country}}).Validate()
		_ = (Position{Latitude: lat, Longitude: lon}).Validate()
	})
}
