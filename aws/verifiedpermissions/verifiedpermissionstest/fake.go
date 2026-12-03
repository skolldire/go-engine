// Package verifiedpermissionstest provides configurable doubles for verifiedpermissions tests.
package verifiedpermissionstest

import (
	"context"

	"github.com/skolldire/go-engine/aws/verifiedpermissions"
)

// Authorizer adapts a test function to the application port.
type Authorizer func(ctx context.Context, request verifiedpermissions.Request) (verifiedpermissions.Decision, error)

// IsAuthorized calls the configured function.
func (f Authorizer) IsAuthorized(ctx context.Context, request verifiedpermissions.Request) (verifiedpermissions.Decision, error) {
	return f(ctx, request)
}
