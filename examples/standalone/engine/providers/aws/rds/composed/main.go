package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/config/viper"
	"github.com/skolldire/go-engine/database/postgres"
	"github.com/skolldire/go-engine/engine"
	"github.com/skolldire/go-engine/engine/providers/aws/rds"
)

func main() {
	path := os.Getenv("RDS_POSTGRES_CONFIG")
	if path == "" {
		return
	}
	if err := run(path); err != nil {
		log.Fatal(err)
	}
}

func run(path string) (err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	files := viper.DefaultConfig()
	files.Files = []string{path}
	source, err := viper.New(files, viper.Dependencies{})
	if err != nil {
		return err
	}
	settings, err := engine.Load(ctx, engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{source}})
	if err != nil {
		return err
	}
	session, err := core.Load(ctx, core.DefaultConfig())
	if err != nil {
		return err
	}
	native, err := pgx.ParseConfig("host=localhost user=postgres dbname=postgres sslmode=disable")
	if err != nil {
		return err
	}
	deps := postgres.Dependencies{ConnConfig: native}
	if path := os.Getenv("RDS_CA_BUNDLE"); path != "" {
		// #nosec G304 -- this is an operator-configured CA bundle.
		pem, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		roots := x509.NewCertPool()
		if !roots.AppendCertsFromPEM(pem) {
			return errors.New("invalid RDS CA bundle")
		}
		deps.TLSConfig = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
	}
	pool, err := rds.Open(ctx, settings, session, rds.Config{Instance: "rds"}, deps)
	if err != nil {
		return err
	}
	var stack engine.Stack
	if err := stack.Defer("RDS pool", func(context.Context) error { return pool.Close() }); err != nil {
		return errors.Join(err, pool.Close())
	}
	defer func() { err = errors.Join(err, stack.Close(context.Background())) }()
	var user string
	if err := pool.DB().QueryRowContext(ctx, "SELECT current_user").Scan(&user); err != nil {
		return err
	}
	log.Printf("Connected as %s", user)
	return nil
}
