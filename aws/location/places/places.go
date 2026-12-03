// Package places exposes typed forward and reverse geocoding for Amazon Location Places V2.
package places

import (
	"context"
	"errors"
	"math"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/geoplaces"
	"github.com/aws/aws-sdk-go-v2/service/geoplaces/types"
	"github.com/skolldire/go-engine/aws/core"
)

// Config supplies the default forward country filter and result limit.
type Config struct {
	Countries  []string `mapstructure:"countries"`
	MaxResults int32    `mapstructure:"max_results"`
}

// ConfigError identifies invalid settings or request input.
type ConfigError = core.ConfigError

// DefaultConfig returns a limit of five results per request.
func DefaultConfig() Config { return Config{MaxResults: 5} }

// Validate checks the configured filter and limit. Zero selects the default limit.
func (c Config) Validate() error {
	_, err := c.normalized()
	return err
}

func (c Config) normalized() (Config, error) {
	if c.MaxResults < 0 || c.MaxResults > 100 {
		return Config{}, &ConfigError{Field: "max_results", Reason: "must be between 1 and 100, or zero for the default"}
	}
	countries, err := normalizeCountries(c.Countries)
	if err != nil {
		return Config{}, err
	}
	c.Countries = countries
	if c.MaxResults == 0 {
		c.MaxResults = DefaultConfig().MaxResults
	}
	return c, nil
}

var countryCode = regexp.MustCompile(`^[A-Z]{2,3}$`)

func normalizeCountries(countries []string) ([]string, error) {
	if len(countries) > 100 {
		return nil, &ConfigError{Field: "countries", Reason: "allows at most 100 country codes"}
	}
	if len(countries) == 0 {
		return nil, nil
	}
	normalized := make([]string, len(countries))
	for i, value := range countries {
		code := strings.ToUpper(strings.TrimSpace(value))
		if !countryCode.MatchString(code) {
			return nil, &ConfigError{Field: "countries", Reason: "requires two- or three-letter country codes"}
		}
		normalized[i] = code
	}
	return normalized, nil
}

// Dependencies supplies optional per-operation middleware.
type Dependencies struct{ Wrap core.Middleware }

// Client performs geocoding on a shared AWS session.
type Client struct {
	session *core.Session
	native  *sdk.Client
	cfg     Config
	deps    Dependencies
}

// New configures a Places V2 client without contacting AWS.
func New(session *core.Session, cfg Config, deps Dependencies) (*Client, error) {
	if session == nil {
		return nil, &ConfigError{Field: "session", Reason: "is required"}
	}
	cfg, err := cfg.normalized()
	if err != nil {
		return nil, err
	}
	return &Client{session: session, native: sdk.NewFromConfig(session.Raw()), cfg: cfg, deps: deps}, nil
}

// Raw exposes the SDK client for advanced Places V2 operations.
func (c *Client) Raw() *sdk.Client { return c.native }

// Position holds named WGS 84 coordinates.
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

// GeocodeQuery provides an address or place name. Nonempty Countries overrides
// the profile's default forward country filter.
type GeocodeQuery struct {
	Text      string
	Countries []string
}

// Address contains normalized address fields. Country uses the three-letter
// code if available and falls back to the two-letter code.
type Address struct {
	Label      string `json:"label,omitempty"`
	Street     string `json:"street,omitempty"`
	Number     string `json:"number,omitempty"`
	Locality   string `json:"locality,omitempty"`
	Region     string `json:"region,omitempty"`
	PostalCode string `json:"postal_code,omitempty"`
	Country    string `json:"country,omitempty"`
}

// Place is a geocoding candidate with named coordinates and address fields.
type Place struct {
	ID       string   `json:"id"`
	Title    string   `json:"title,omitempty"`
	Position Position `json:"position"`
	Address  Address  `json:"address"`
}

// Geocode searches for places by address or name and preserves service order.
func (c *Client) Geocode(ctx context.Context, query GeocodeQuery) ([]Place, error) {
	text := strings.TrimSpace(query.Text)
	if text == "" || !utf8.ValidString(text) || utf8.RuneCountInString(text) > 200 {
		return nil, &ConfigError{Field: "text", Reason: "must contain 1 to 200 valid characters"}
	}
	countries := c.cfg.Countries
	if len(query.Countries) > 0 {
		var err error
		countries, err = normalizeCountries(query.Countries)
		if err != nil {
			return nil, err
		}
	}
	input := &sdk.GeocodeInput{QueryText: aws.String(text), MaxResults: aws.Int32(c.cfg.MaxResults)}
	if len(countries) > 0 {
		input.Filter = &types.GeocodeFilter{IncludeCountries: countries}
	}
	return core.Call(ctx, c.session, c.deps.Wrap, "geocode address", "", func(ctx context.Context) ([]Place, error) {
		result, err := c.native.Geocode(ctx, input)
		if err != nil {
			return nil, err
		}
		matches := make([]Place, 0, len(result.ResultItems))
		for _, item := range result.ResultItems {
			place, err := mapPlace(item.PlaceId, item.Title, item.Position, item.Address)
			if err != nil {
				return nil, err
			}
			matches = append(matches, place)
		}
		return matches, nil
	})
}

// ReverseGeocode finds places near a WGS 84 point and preserves service order.
func (c *Client) ReverseGeocode(ctx context.Context, position Position) ([]Place, error) {
	if err := position.Validate(); err != nil {
		return nil, err
	}
	return core.Call(ctx, c.session, c.deps.Wrap, "reverse geocode", "", func(ctx context.Context) ([]Place, error) {
		result, err := c.native.ReverseGeocode(ctx, &sdk.ReverseGeocodeInput{
			QueryPosition: []float64{position.Longitude, position.Latitude}, MaxResults: aws.Int32(c.cfg.MaxResults),
		})
		if err != nil {
			return nil, err
		}
		matches := make([]Place, 0, len(result.ResultItems))
		for _, item := range result.ResultItems {
			place, err := mapPlace(item.PlaceId, item.Title, item.Position, item.Address)
			if err != nil {
				return nil, err
			}
			matches = append(matches, place)
		}
		return matches, nil
	})
}

func mapPlace(id, title *string, coords []float64, address *types.Address) (Place, error) {
	if len(coords) != 2 || aws.ToString(id) == "" {
		return Place{}, errors.New("missing position or ID in Places result")
	}
	position := Position{Longitude: coords[0], Latitude: coords[1]}
	if position.Validate() != nil {
		return Place{}, errors.New("invalid coordinates in Places result")
	}
	place := Place{ID: aws.ToString(id), Title: aws.ToString(title), Position: position}
	if address != nil {
		place.Address = Address{Label: aws.ToString(address.Label), Street: aws.ToString(address.Street), Number: aws.ToString(address.AddressNumber),
			Locality: aws.ToString(address.Locality), PostalCode: aws.ToString(address.PostalCode)}
		if address.Country != nil {
			place.Address.Country = aws.ToString(address.Country.Code3)
			if place.Address.Country == "" {
				place.Address.Country = aws.ToString(address.Country.Code2)
			}
		}
		if address.Region != nil {
			place.Address.Region = aws.ToString(address.Region.Code)
			if place.Address.Region == "" {
				place.Address.Region = aws.ToString(address.Region.Name)
			}
		}
	}
	return place, nil
}
