package main

import (
	"math"

	"github.com/skolldire/go-engine/aws/s3vectors"
	"github.com/skolldire/go-engine/config"
)

func supportGroupingDistance(settings *config.Snapshot, vectorProfile, embeddingProfile string) (*float64, error) {
	const section = "support_grouping"
	if !settings.Has(section) {
		return nil, nil
	}
	if vectorProfile == "" || embeddingProfile == "" {
		return nil, &config.ConfigError{Field: section, Reason: "requires application.s3vectors and application.support_embeddings"}
	}
	if !settings.Has(section + ".max_distance") {
		return nil, &config.ConfigError{Field: section + ".max_distance", Reason: "is required"}
	}
	var grouping struct {
		MaxDistance float64 `mapstructure:"max_distance"`
	}
	if err := settings.Decode(section, &grouping); err != nil {
		return nil, err
	}
	distance := grouping.MaxDistance
	if distance < 0 || math.IsNaN(distance) || math.IsInf(distance, 0) {
		return nil, &config.ConfigError{Field: section + ".max_distance", Reason: "must be finite and nonnegative"}
	}
	return &distance, nil
}

type supportGrouping struct {
	Similar  []s3vectors.Hit[supportCaseMetadata] `json:"similar"`
	Separate []s3vectors.Hit[supportCaseMetadata] `json:"separate"`
}

func groupSupportCases(hits []s3vectors.Hit[supportCaseMetadata], maxDistance float64) supportGrouping {
	group := supportGrouping{
		Similar:  []s3vectors.Hit[supportCaseMetadata]{},
		Separate: []s3vectors.Hit[supportCaseMetadata]{},
	}
	for _, hit := range hits {
		if float64(hit.Distance) <= maxDistance {
			group.Similar = append(group.Similar, hit)
		} else {
			group.Separate = append(group.Separate, hit)
		}
	}
	return group
}
