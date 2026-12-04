// Package routestest provides configurable doubles for routes tests.
package routestest

import (
	"context"

	"github.com/skolldire/go-engine/aws/location/routes"
)

// Calculator adapts a test function to the application port.
type Calculator func(ctx context.Context, request routes.Request) (routes.Estimate, error)

// Calculate calls the configured function.
func (f Calculator) Calculate(ctx context.Context, request routes.Request) (routes.Estimate, error) {
	return f(ctx, request)
}
