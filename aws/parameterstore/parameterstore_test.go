package parameterstore_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/skolldire/go-engine/aws/parameterstore"
	"github.com/skolldire/go-engine/config"
)

type readFunc func(context.Context, string) (string, error)

func (f readFunc) Get(ctx context.Context, name string) (string, error) { return f(ctx, name) }

func TestSourceOverlaysOnlyBoundFields(t *testing.T) {
	cfg := parameterstore.Config{Bindings: map[string]string{"app.host": "/host", "app.alias": "/host"}}
	calls := 0
	source, err := parameterstore.New(cfg, parameterstore.Dependencies{Store: readFunc(func(_ context.Context, name string) (string, error) {
		calls++
		if name != "/host" {
			t.Fatalf("unexpected parameter %q", name)
		}
		return "${LITERAL}", nil
	})})
	if err != nil {
		t.Fatal(err)
	}
	cfg.Bindings["app.host"] = "/mutated"
	loader, err := config.New(config.DefaultConfig(), config.Dependencies{Sources: []config.Source{localSource{}, source}})
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := loader.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var got struct{ Host, Alias, Port string }
	if err := snapshot.Decode("app", &got); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || !reflect.DeepEqual(got, struct{ Host, Alias, Port string }{"${LITERAL}", "${LITERAL}", "8080"}) {
		t.Fatalf("got %+v after %d reads", got, calls)
	}
}

type localSource struct{}

func (localSource) Load(context.Context) (config.Document, error) {
	return config.Document{"app": map[string]any{"host": "localhost", "port": "8080"}}, nil
}

type fixedDocument config.Document

func (d fixedDocument) Load(context.Context) (config.Document, error) {
	return config.Document(d), nil
}

func TestDecoratorPreservesLocalSource(t *testing.T) {
	base := fixedDocument{"app": map[string]any{"host": "localhost", "port": 8080}}
	cfg := parameterstore.Config{Bindings: map[string]string{"app.host": "/host"}}
	decorated, err := parameterstore.Decorate(base, cfg, parameterstore.Dependencies{Store: readFunc(func(context.Context, string) (string, error) {
		return "remote", nil
	})})
	if err != nil {
		t.Fatal(err)
	}
	got, err := decorated.Load(t.Context())
	if err != nil || !reflect.DeepEqual(got["app"], map[string]any{"host": "remote", "port": 8080}) {
		t.Fatalf("got %v, %v", got, err)
	}
	if got := base["app"].(map[string]any)["host"]; got != "localhost" {
		t.Fatalf("base host changed to %v", got)
	}
	base["app"] = []any{"invalid parent"}
	if _, err := decorated.Load(t.Context()); err == nil {
		t.Fatal("accepted an incompatible parent field")
	}
}

func TestRejectsInvalidBindingsAndPreservesReadError(t *testing.T) {
	for _, bindings := range []map[string]string{
		nil, {"A.b": "/value"}, {"a..b": "/value"}, {"a": " "}, {"a": "/one", "a-b": "/two", "a.b.c": "/three"},
	} {
		if err := (parameterstore.Config{Bindings: bindings}).Validate(); err == nil {
			t.Fatalf("accepted %v", bindings)
		}
	}
	missing := errors.New("parameter missing")
	source, err := parameterstore.New(parameterstore.Config{Bindings: map[string]string{"app.host": "/missing"}}, parameterstore.Dependencies{
		Store: readFunc(func(context.Context, string) (string, error) { return "", missing }),
	})
	if err != nil {
		t.Fatal(err)
	}
	if result, err := source.Load(t.Context()); result != nil || !errors.Is(err, missing) {
		t.Fatalf("got %v, %v", result, err)
	}
}

func FuzzBindings(f *testing.F) {
	f.Add("app.host", "/host")
	f.Add("app..host", "/host")
	f.Fuzz(func(t *testing.T, field, name string) {
		cfg := parameterstore.Config{Bindings: map[string]string{field: name}}
		source, err := parameterstore.New(cfg, parameterstore.Dependencies{Store: readFunc(func(context.Context, string) (string, error) {
			return "test", nil
		})})
		if err == nil {
			if _, err := source.Load(t.Context()); err != nil {
				t.Fatal(err)
			}
		}
	})
}
