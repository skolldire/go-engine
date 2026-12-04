package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"

	"github.com/skolldire/go-engine/database/gorm"
	"github.com/skolldire/go-engine/database/gorm/mysql"
	sqlbackend "github.com/skolldire/go-engine/database/mysql"
	"github.com/skolldire/go-engine/health"
	native "gorm.io/gorm"
)

type order struct {
	ID     uint
	Status string
}

func open(ctx context.Context) (*gorm.Client, error) {
	addr := os.Getenv("GO_ENGINE_TEST_MYSQL_ADDR")
	flavor := "mysql"
	if addr == "" {
		addr = os.Getenv("GO_ENGINE_TEST_MARIADB_ADDR")
		flavor = "mariadb"
	}
	if addr == "" {
		return nil, nil
	}
	host, port, err := parseAddr(addr)
	if err != nil {
		return nil, err
	}
	cfg := sqlbackend.DefaultConfig()
	cfg.Host, cfg.Port, cfg.Database = host, port, "l11"
	cfg.Username, cfg.Password, cfg.TLSMode, cfg.Flavor = "l11", "l11test", "disable", flavor
	connector, err := sqlbackend.Connector(cfg, sqlbackend.Dependencies{})
	if err != nil {
		return nil, err
	}
	pool := sql.OpenDB(connector)
	dialect, err := mysql.New(pool, mysql.DefaultConfig())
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

func parseAddr(addr string) (string, int, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "", 0, err
	}
	n, err := strconv.Atoi(port)
	return host, n, err
}

func run(ctx context.Context) error {
	client, err := open(ctx)
	if err != nil {
		return err
	}
	if client == nil {
		fmt.Println("Set GO_ENGINE_TEST_MYSQL_ADDR or GO_ENGINE_TEST_MARIADB_ADDR to run the database example")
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
