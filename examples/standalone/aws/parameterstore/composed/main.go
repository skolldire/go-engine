package main

import (
	"context"
	"log"
	"testing/fstest"

	"github.com/skolldire/go-engine/aws/parameterstore"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/config/viper"
)

type store struct{}

func (store) Get(context.Context, string) (string, error) { return "orders", nil }

func main() {
	cfg := viper.DefaultConfig()
	cfg.Files = []string{"application.yaml"}
	local, err := viper.New(cfg, viper.Dependencies{FS: fstest.MapFS{
		"application.yaml": {Data: []byte("app: {port: 8080, queue: local-orders}")},
	}})
	if err != nil {
		log.Fatal(err)
	}
	source, err := parameterstore.Decorate(local, parameterstore.Config{Bindings: map[string]string{"app.queue": "/orders/queue"}}, parameterstore.Dependencies{Store: store{}})
	if err != nil {
		log.Fatal(err)
	}
	loader, err := config.New(config.DefaultConfig(), config.Dependencies{Sources: []config.Source{source}})
	if err != nil {
		log.Fatal(err)
	}
	snapshot, err := loader.Load(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	var got struct {
		Port  int
		Queue string
	}
	if err := snapshot.Decode("app", &got); err != nil || got.Port != 8080 || got.Queue != "orders" {
		log.Fatalf("settings %+v: %v", got, err)
	}
}
