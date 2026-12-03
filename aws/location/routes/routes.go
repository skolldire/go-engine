// Package routes returns typed point-to-point estimates from Amazon Location Routes V2.
package routes

import (
	"context"
	"errors"
	"math"
	"slices"

	sdk "github.com/aws/aws-sdk-go-v2/service/georoutes"
	"github.com/aws/aws-sdk-go-v2/service/georoutes/types"
	"github.com/skolldire/go-engine/aws/core"
)

// TravelMode selects how the journey is made.
type TravelMode string

const (
	// Car routes a passenger car.
	Car TravelMode = "Car"
	// Truck routes a truck.
	Truck TravelMode = "Truck"
	// Pedestrian routes a walking journey.
	Pedestrian TravelMode = "Pedestrian"
	// Scooter routes a scooter.
	Scooter TravelMode = "Scooter"
)

// Config sets the travel mode and an optional default origin.
type Config struct {
	TravelMode TravelMode
	Origin     *Position
}

// ConfigError identifies invalid settings or request input.
type ConfigError = core.ConfigError

// DefaultConfig selects passenger-car routing.
func DefaultConfig() Config { return Config{TravelMode: Car} }

// Validate checks configured mode and origin. An empty mode selects Car.
func (c Config) Validate() error {
	if c.TravelMode != "" && !slices.Contains(types.RouteTravelMode("").Values(), types.RouteTravelMode(c.TravelMode)) {
		return &ConfigError{Field: "travel_mode", Reason: "must be a supported Routes V2 travel mode"}
	}
	if c.Origin != nil {
		return c.Origin.Validate()
	}
	return nil
}

// Dependencies supplies optional operation middleware.
type Dependencies struct{ Wrap core.Middleware }

// Client calculates route estimates using a shared AWS session.
type Client struct {
	session *core.Session
	native  *sdk.Client
	cfg     Config
	deps    Dependencies
}

// New constructs a client without contacting AWS.
func New(session *core.Session, cfg Config, deps Dependencies) (*Client, error) {
	if session == nil {
		return nil, &ConfigError{Field: "session", Reason: "is required"}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if cfg.TravelMode == "" {
		cfg.TravelMode = DefaultConfig().TravelMode
	}
	if cfg.Origin != nil {
		origin := *cfg.Origin
		cfg.Origin = &origin
	}
	return &Client{session: session, native: sdk.NewFromConfig(session.Raw()), cfg: cfg, deps: deps}, nil
}

// Raw exposes the SDK client for advanced Routes V2 operations.
func (c *Client) Raw() *sdk.Client { return c.native }

// Position holds WGS 84 latitude and longitude.
type Position struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// Validate checks that both coordinates are finite and in range.
func (p Position) Validate() error {
	if math.IsNaN(p.Latitude) || p.Latitude < -90 || p.Latitude > 90 {
		return &ConfigError{Field: "latitude", Reason: "must be between -90 and 90"}
	}
	if math.IsNaN(p.Longitude) || p.Longitude < -180 || p.Longitude > 180 {
		return &ConfigError{Field: "longitude", Reason: "must be between -180 and 180"}
	}
	return nil
}

// Request specifies a destination and optionally overrides the configured origin.
type Request struct {
	Origin      *Position
	Destination Position
}

// Estimate contains the distance in meters and duration in seconds.
type Estimate struct {
	DistanceMeters  int64 `json:"distance_meters"`
	DurationSeconds int64 `json:"duration_seconds"`
}

// Calculate returns the summary of the service's primary route.
func (c *Client) Calculate(ctx context.Context, req Request) (Estimate, error) {
	origin := req.Origin
	if origin == nil {
		origin = c.cfg.Origin
	}
	if origin == nil {
		return Estimate{}, &ConfigError{Field: "origin", Reason: "is required"}
	}
	if err := origin.Validate(); err != nil {
		return Estimate{}, err
	}
	if err := req.Destination.Validate(); err != nil {
		return Estimate{}, err
	}
	input := &sdk.CalculateRoutesInput{
		Origin:      []float64{origin.Longitude, origin.Latitude},
		Destination: []float64{req.Destination.Longitude, req.Destination.Latitude},
		TravelMode:  types.RouteTravelMode(c.cfg.TravelMode), LegGeometryFormat: types.GeometryFormatSimple,
		LegAdditionalFeatures: []types.RouteLegAdditionalFeature{types.RouteLegAdditionalFeatureSummary},
	}
	return core.Call(ctx, c.session, c.deps.Wrap, "calculate route", "", func(ctx context.Context) (Estimate, error) {
		result, err := c.native.CalculateRoutes(ctx, input)
		if err != nil {
			return Estimate{}, err
		}
		if len(result.Routes) == 0 {
			return Estimate{}, core.ErrNotFound
		}
		summary := result.Routes[0].Summary
		if summary == nil || summary.Distance < 0 || summary.Duration < 0 {
			return Estimate{}, errors.New("missing or invalid route summary")
		}
		return Estimate{DistanceMeters: summary.Distance, DurationSeconds: summary.Duration}, nil
	})
}
