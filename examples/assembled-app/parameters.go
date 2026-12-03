package main

import (
	"context"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/parameterstore"
	"github.com/skolldire/go-engine/aws/secrets"
	"github.com/skolldire/go-engine/config"
)

type settingsDocument config.Document

func (d settingsDocument) Load(context.Context) (config.Document, error) {
	return config.Document(d), nil
}

func withParameters(local config.Source, bootstrap *config.Snapshot, app appConfig, session *core.Session) (config.Source, error) {
	var paths struct {
		Queue      string `mapstructure:"queue"`
		InboxQueue string `mapstructure:"inbox_queue"`
		RedisHost  string `mapstructure:"redis_host"`
		Function   string `mapstructure:"function"`
	}
	if err := bootstrap.Decode("parameter_store", &paths); err != nil {
		return nil, err
	}
	store, err := secrets.New(session, secrets.DefaultConfig(), secrets.Dependencies{})
	if err != nil {
		return nil, err
	}
	return parameterstore.Decorate(local, parameterstore.Config{Bindings: map[string]string{
		"aws.queue.instances." + app.Queue + ".name":      paths.Queue,
		"aws.queue.instances." + app.InboxQueue + ".name": paths.InboxQueue,
		"redis.instances." + app.Redis + ".host":          paths.RedisHost,
		"lambda.name":                                     paths.Function,
	}}, parameterstore.Dependencies{Store: store})
}
