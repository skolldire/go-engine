package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math"

	"github.com/skolldire/go-engine/aws/core"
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

func supportCaseGroupID(ctx context.Context, index *s3vectors.Client[supportCaseMetadata], vector s3vectors.Vector[supportCaseMetadata], maxDistance float64) (string, error) {
	existing, err := index.GetMetadata(ctx, vector.Key)
	if err != nil && !errors.Is(err, core.ErrNotFound) {
		return "", err
	}
	if existing.GroupID != "" {
		return existing.GroupID, nil
	}
	hits, err := index.Query(ctx, s3vectors.Query{Values: vector.Values, TopK: 100})
	if err != nil {
		return "", err
	}
	for _, hit := range hits {
		if hit.Metadata.GroupID != "" && float64(hit.Distance) <= maxDistance {
			return hit.Metadata.GroupID, nil
		}
	}
	seed := sha256.Sum256([]byte(vector.Key))
	return "group-" + hex.EncodeToString(seed[:]), nil
}
