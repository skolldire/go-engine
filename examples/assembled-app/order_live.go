package main

import (
	"context"
	"strings"

	"github.com/skolldire/go-engine/aws/appsync/events"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/config"
	liveprovider "github.com/skolldire/go-engine/engine/providers/aws/appsync/events"
)

func orderChannel(id string) events.Channel { return events.Channel("/orders/" + id) }

func validNotificationID(id string) bool {
	return !strings.Contains(id, "/") && orderChannel(id).Validate() == nil
}

func openOrderNotifications(ctx context.Context, settings *config.Snapshot, session *core.Session, profile string) (func(context.Context, orderSavedEnvelope) error, error) {
	if profile == "" {
		return nil, nil
	}
	client, err := liveprovider.Open[orderSavedEnvelope](ctx, settings, session, liveprovider.Config{Instance: profile}, events.Dependencies{})
	if err != nil {
		return nil, err
	}
	return func(ctx context.Context, event orderSavedEnvelope) error {
		return client.Publish(ctx, orderChannel(event.Detail.ID), event)
	}, nil
}
