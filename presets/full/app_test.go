package full

import (
	"errors"
	"testing"

	"github.com/skolldire/go-engine/config"
)

func TestOpenRequiresCompositionInputs(t *testing.T) {
	_, err := Open(t.Context(), nil, nil, DefaultConfig(), Dependencies{})
	if !errors.Is(err, config.ErrInvalidConfig) {
		t.Fatal(err)
	}
}

func FuzzConfig(f *testing.F) {
	f.Add("primary")
	f.Fuzz(func(t *testing.T, alias string) {
		cfg := DefaultConfig()
		cfg.SQL = alias
		cfg.HTTP.Router.AllowedHosts = []string{"localhost"}
		cfg.HTTP.Server.Listen = "127.0.0.1:0"
		cfg.HTTP.EnableOperations = false
		if err := cfg.Validate(); (err == nil) != (alias != "") {
			t.Fatal(err)
		}
	})
}
