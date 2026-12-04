// Package integration_test exercises real SQL backends; no service is implicit.
package integration_test

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"net"
	"os"
	"runtime/pprof"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	atomic "github.com/skolldire/go-engine/database/atomic"
	my "github.com/skolldire/go-engine/database/mysql"
	pg "github.com/skolldire/go-engine/database/postgres"
)

func TestServers(t *testing.T) {
	for _, service := range []struct{ backend, addressEnv string }{
		{"postgres", "GO_ENGINE_TEST_POSTGRES_ADDR"},
		{"mysql", "GO_ENGINE_TEST_MYSQL_ADDR"},
		{"mariadb", "GO_ENGINE_TEST_MARIADB_ADDR"},
	} {
		backend := service.backend
		t.Run(backend, func(t *testing.T) {
			addr := os.Getenv(service.addressEnv)
			if addr == "" {
				t.Skipf("set %s to run against %s", service.addressEnv, backend)
			}
			host, portText, e := net.SplitHostPort(addr)
			if e != nil {
				t.Fatal(e)
			}
			port, e := strconv.Atoi(portText)
			if e != nil {
				t.Fatal(e)
			}
			var pool *atomic.Pool
			if backend == "postgres" {
				cfg := pg.DefaultConfig()
				cfg.Host = host
				cfg.Port = port
				cfg.Database = "l11"
				cfg.Username = "l11"
				cfg.Password = "l11test"
				cfg.TLSMode = "disable"
				native, e := pgx.ParseConfig("sslmode=disable")
				if e != nil {
					t.Fatal(e)
				}
				t.Setenv("PGHOST", "l11-invalid-host")
				t.Setenv("PGSERVICE", "l11-must-not-be-read")
				t.Setenv("PGPASSFILE", "l11-missing-passfile")
				pool, e = pg.Open(context.Background(), cfg, pg.Dependencies{ConnConfig: native})
				if e != nil {
					t.Fatal(e)
				}
			} else {
				cfg := my.DefaultConfig()
				cfg.Host = host
				cfg.Port = port
				cfg.Database = "l11"
				cfg.Username = "l11"
				cfg.Password = "l11test"
				cfg.Flavor = backend
				cfg.TLSMode = "disable"
				pool, e = my.Open(context.Background(), cfg, my.Dependencies{})
				if e != nil {
					t.Fatal(e)
				}
			}
			defer func() {
				if e := pool.Close(); e != nil {
					t.Error(e)
				}
			}()
			db := pool.DB()
			if backend != "postgres" {
				var zone string
				if err := db.QueryRow("SELECT @@session.time_zone").Scan(&zone); err != nil || zone != "+00:00" {
					t.Fatal("UTC session policy not applied", zone, err)
				}
			}
			if _, e = db.Exec("DROP TABLE IF EXISTS l11_orders"); e != nil {
				t.Fatal(e)
			}
			if _, e = db.Exec("CREATE TABLE l11_orders (id INTEGER PRIMARY KEY, amount INTEGER NOT NULL)"); e != nil {
				t.Fatal(e)
			}
			insert := "INSERT INTO l11_orders VALUES (?,?)"
			if backend == "postgres" {
				insert = "INSERT INTO l11_orders VALUES ($1,$2)"
			}
			if e = pool.Tx(context.Background(), nil, func(ctx context.Context, tx *sql.Tx) error { _, e := tx.ExecContext(ctx, insert, 1, 42); return e }); e != nil {
				t.Fatal(e)
			}
			sentinel := errors.New("private partial operation")
			if e = pool.Tx(context.Background(), nil, func(ctx context.Context, tx *sql.Tx) error {
				if _, e := tx.ExecContext(ctx, insert, 2, 90); e != nil {
					return e
				}
				return sentinel
			}); !errors.Is(e, sentinel) {
				t.Fatal(e)
			}
			var count int
			if e = db.QueryRow("SELECT COUNT(*) FROM l11_orders").Scan(&count); e != nil || count != 1 {
				t.Fatal(count, e)
			}
			var workers sync.WaitGroup
			for range 8 {
				workers.Go(func() {
					for range 10 {
						if err := pool.Tx(context.Background(), nil, func(ctx context.Context, tx *sql.Tx) error {
							var value int
							if err := tx.QueryRowContext(ctx, "SELECT 42").Scan(&value); err != nil {
								return err
							}
							if value != 42 {
								return errors.New("unexpected scalar")
							}
							return nil
						}); err != nil {
							t.Error(err)
							return
						}
					}
				})
			}
			workers.Wait()
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if e = pool.Check(ctx); e == nil {
				t.Fatal("canceled check accepted")
			}
		})
	}
}

func TestStressServers(t *testing.T) {
	if os.Getenv("HARNESSSQLINTEGRATION_STRESS") == "" {
		t.Skip("separate real stress campaign")
	}
	for range 3 {
		TestServers(t)
	}
}

func TestNoLeakedResources(t *testing.T) {
	var report bytes.Buffer
	if e := pprof.Lookup("goroutineleak").WriteTo(&report, 1); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(report.String(), "total 0") {
		t.Fatal(report.String())
	}
}
