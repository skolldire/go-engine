// Package ststest provides configurable doubles for sts tests.
package ststest

import (
	"context"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/sts"
)

// Assumer adapts a test function to the application port.
type Assumer func(ctx context.Context, source *core.Session, cfg sts.Config) (*core.Session, error)

// AssumeRole calls the configured function.
func (f Assumer) AssumeRole(ctx context.Context, source *core.Session, cfg sts.Config) (*core.Session, error) {
	return f(ctx, source, cfg)
}
