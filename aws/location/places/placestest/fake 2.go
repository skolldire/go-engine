// Package placestest provides configurable doubles for places tests.
package placestest

import (
	"context"

	"github.com/skolldire/go-engine/aws/location/places"
)

// Geocoder delegates operations to the callbacks configured by the test.
type Geocoder struct {
	GeocodeFunc        func(ctx context.Context, query places.GeocodeQuery) ([]places.Place, error)
	ReverseGeocodeFunc func(ctx context.Context, position places.Position) ([]places.Place, error)
}

// Geocode calls the configured function.
func (f Geocoder) Geocode(ctx context.Context, query places.GeocodeQuery) ([]places.Place, error) {
	return f.GeocodeFunc(ctx, query)
}

// ReverseGeocode calls the configured function.
func (f Geocoder) ReverseGeocode(ctx context.Context, position places.Position) ([]places.Place, error) {
	return f.ReverseGeocodeFunc(ctx, position)
}
