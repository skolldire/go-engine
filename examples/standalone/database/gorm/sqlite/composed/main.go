package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"

	"github.com/skolldire/go-engine/database/gorm"
	"github.com/skolldire/go-engine/database/gorm/sqlite"
	sqlbackend "github.com/skolldire/go-engine/database/sqlite"
	"github.com/skolldire/go-engine/health"
	native "gorm.io/gorm"
)

type order struct {
	ID     uint
	Status string
}

func open(ctx context.Context) (*gorm.Client, error) {
	cfg := sqlbackend.DefaultConfig()
	cfg.Path = ":memory:"
	connector, err := sqlbackend.Connector(cfg)
	if err != nil {
		return nil, err
	}
	pool := sql.OpenDB(connector)
	dialect, err := sqlite.New(pool, sqlite.DefaultConfig())
	if err != nil {
		_ = pool.Close()
		return nil, err
	}
	cfgGORM := gorm.DefaultConfig()
	cfgGORM.Pool = cfg.Pool
	cfgGORM.TablePrefix = "l12_" + rand.Text() + "_"
	client, err := gorm.Open(ctx, cfgGORM, dialect)
	if err != nil {
		_ = pool.Close()
	}
	return client, err
}

func run(ctx context.Context) error {
	client, err := open(ctx)
	if err != nil {
		return err
	}
	if client == nil {
		fmt.Println("Set the L11 service address to run the database example")
		return nil
	}
	defer func() { _ = client.Close() }()
	h, err := health.New(health.DefaultConfig())
	if err != nil {
		return err
	}
	if err := h.Register("database", health.CheckerFunc(client.Ping)); err != nil {
		return err
	}
	if _, err := h.Ready(ctx); err != nil {
		return err
	}
	if err := client.Migrate(ctx, &order{}); err != nil {
		return err
	}
	defer func() { _ = client.WithContext(ctx).Migrator().DropTable(&order{}) }()

	row := order{Status: "ready"}
	if err := client.Transaction(ctx, func(tx *native.DB) error {
		return tx.Create(&row).Error
	}); err != nil {
		return err
	}

	rollback := errors.New("rollback")
	if err := client.Transaction(ctx, func(tx *native.DB) error {
		if err := tx.Model(&row).Update("status", "broken").Error; err != nil {
			return err
		}
		return rollback
	}); !errors.Is(err, rollback) {
		return fmt.Errorf("unexpected rollback error: %v", err)
	}

	var got order
	if err := client.WithContext(ctx).First(&got, row.ID).Error; err != nil {
		return err
	}
	if got.Status != "ready" {
		return fmt.Errorf("unexpected order status: %s", got.Status)
	}
	fmt.Println("GORM migration, query and rollback succeeded")
	return nil
}

func main() {
	if err := run(context.Background()); err != nil {
		panic(err)
	}
}
