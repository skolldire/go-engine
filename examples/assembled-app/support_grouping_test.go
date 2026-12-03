package main

import (
	"errors"
	"testing"
	"testing/fstest"

	"github.com/skolldire/go-engine/aws/s3vectors"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/config/viper"
	"github.com/skolldire/go-engine/engine"
)

func TestSupportGroupingConfig(t *testing.T) {
	for _, test := range []struct {
		name, yaml, embeddings string
		want                   *float64
		invalid                bool
	}{
		{name: "disabled", yaml: "aws: {}"},
		{name: "zero is an exact match", yaml: "support_grouping: {max_distance: 0}", embeddings: "titan", want: new(float64)},
		{name: "missing limit", yaml: "support_grouping: {unexpected: true}", embeddings: "titan", invalid: true},
		{name: "negative limit", yaml: "support_grouping: {max_distance: -0.1}", embeddings: "titan", invalid: true},
		{name: "missing model", yaml: "support_grouping: {max_distance: 0.7}", invalid: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			file := viper.DefaultConfig()
			file.Files = []string{"app.yaml"}
			source, err := viper.New(file, viper.Dependencies{FS: fstest.MapFS{"app.yaml": {Data: []byte(test.yaml)}}})
			if err != nil {
				t.Fatal(err)
			}
			settings, err := engine.Load(t.Context(), engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{source}})
			if err != nil {
				t.Fatal(err)
			}
			distance, err := supportGroupingDistance(settings, "support", test.embeddings)
			if test.invalid {
				if !errors.Is(err, config.ErrInvalidConfig) {
					t.Fatalf("expected invalid grouping configuration, got %v", err)
				}
				return
			}
			if err != nil || (distance == nil) != (test.want == nil) || (distance != nil && *distance != *test.want) {
				t.Fatalf("unexpected threshold %v, %v", distance, err)
			}
		})
	}
}

func TestGroupSupportCasesIncludesBoundary(t *testing.T) {
	hits := []s3vectors.Hit[supportCaseMetadata]{
		{Key: "exact", Distance: 0},
		{Key: "boundary", Distance: 0.5},
		{Key: "outside", Distance: 0.51},
	}
	group := groupSupportCases(hits, 0.5)
	if len(group.Similar) != 2 || group.Similar[1].Key != "boundary" || len(group.Separate) != 1 || group.Separate[0].Key != "outside" {
		t.Fatalf("unexpected grouping %+v", group)
	}
}
