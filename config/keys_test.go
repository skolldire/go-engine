package config_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	c "github.com/skolldire/go-engine/config"
)

func TestSnapshotKeys(t *testing.T) {
	l, err := c.New(c.DefaultConfig(), c.Dependencies{Sources: []c.Source{source(c.Document{"redis": map[string]any{"instances": map[string]any{"worker": map[string]any{}, "cache": map[string]any{}}}, "empty": map[string]any{}, "scalar": "x"})}})
	if err != nil {
		t.Fatal(err)
	}
	s, err := l.Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path string
		want []string
	}{{"", []string{"empty", "redis", "scalar"}}, {"redis.instances", []string{"cache", "worker"}}, {"empty", []string{}}} {
		got, e := s.Keys(tc.path)
		if e != nil || !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("%q: %v %v", tc.path, got, e)
		}
		if len(got) > 0 {
			got[0] = "changed"
			again, _ := s.Keys(tc.path)
			if !reflect.DeepEqual(again, tc.want) {
				t.Fatal("shared slice")
			}
		}
	}
	if _, e := s.Keys("missing"); !errors.Is(e, c.ErrSectionMissing) {
		t.Fatal(e)
	}
	for _, path := range []string{"scalar", "redis..instances"} {
		_, e := s.Keys(path)
		var ce *c.ConfigError
		if !errors.As(e, &ce) || ce.Field != path {
			t.Fatalf("%q: %v", path, e)
		}
	}
}
