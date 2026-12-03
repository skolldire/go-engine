package profile

import (
	"errors"
	"fmt"
	"strings"
)

// Profile is one of the supported normalized deployment profile names.
type Profile string

const (
	// Local selects the local state or policy value; see its type for semantics.
	Local Profile = "local"
	// Test selects the test state or policy value; see its type for semantics.
	Test Profile = "test"
	// Stage selects the stage state or policy value; see its type for semantics.
	Stage Profile = "stage"
	// Prod selects the prod state or policy value; see its type for semantics.
	Prod Profile = "prod"
)

// ErrUnknownProfile identifies unknown profile. Match it with errors.Is; returned errors may wrap additional private causes.
var ErrUnknownProfile = errors.New("unknown profile")

// ParseScope normalizes whitespace and case, then parses the last hyphen-separated token. Empty input is Local; unknown tokens wrap ErrUnknownProfile.
func ParseScope(scope string) (Profile, error) {
	scope = strings.ToLower(strings.TrimSpace(scope))
	if scope == "" {
		return Local, nil
	}
	token := scope[strings.LastIndexByte(scope, '-')+1:]
	p := Profile(token)
	switch p {
	case Local, Test, Stage, Prod:
		return p, nil
	default:
		return "", fmt.Errorf("%w: %q", ErrUnknownProfile, token)
	}
}

// String returns the underlying profile name without normalization.
func (p Profile) String() string { return string(p) }

// IsLocal reports exact equality with Local.
func (p Profile) IsLocal() bool { return p == Local }

// IsTest reports exact equality with Test.
func (p Profile) IsTest() bool { return p == Test }

// IsStage reports exact equality with Stage.
func (p Profile) IsStage() bool { return p == Stage }

// IsProd reports exact equality with Prod.
func (p Profile) IsProd() bool { return p == Prod }
