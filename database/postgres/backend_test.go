package postgres

import (
	"testing"

	"github.com/jackc/pgx/v5/stdlib"

	"github.com/jackc/pgx/v5"
)

func TestConnector(t *testing.T) {
	native, e := pgx.ParseConfig("host=127.0.0.1 sslmode=disable")
	if e != nil {
		t.Fatal(e)
	}
	d := Dependencies{ConnConfig: native}
	c := DefaultConfig()
	c.Host = "localhost"
	c.Database = "db"
	c.Username = "user"
	c.TLSMode = "disable"
	t.Setenv("PGSERVICE", "invalid-service")
	t.Setenv("PGHOST", "invalid-host")
	if _, e := Connector(c, d); e != nil {
		t.Fatal(e)
	}
	c.Port = 0
	if _, e := Connector(c, d); e == nil {
		t.Fatal("invalid port accepted")
	}
}
func FuzzConfig(f *testing.F) {
	f.Add("localhost", 3306)
	f.Fuzz(func(t *testing.T, host string, port int) {
		if len(host) > 1024 {
			return
		}
		c := DefaultConfig()
		c.Host = host
		c.Port = port
		_ = c.Validate()
	})
}
func BenchmarkValidate(b *testing.B) {
	c := DefaultConfig()
	c.Host = "localhost"
	c.Database = "db"
	c.Username = "user"
	b.ReportAllocs()
	for b.Loop() {
		if e := c.Validate(); e != nil {
			b.Fatal(e)
		}
	}
}

func BenchmarkConnector(b *testing.B) {
	prepared, e := pgx.ParseConfig("host=localhost user=user dbname=db sslmode=disable")
	if e != nil {
		b.Fatal(e)
	}
	prepared.Password = ""
	prepared.Fallbacks = nil
	prepared.RuntimeParams = map[string]string{}
	cfg := DefaultConfig()
	cfg.Host = "localhost"
	cfg.Database = "db"
	cfg.Username = "user"
	cfg.TLSMode = "disable"
	for _, wrapped := range []bool{false, true} {
		name := "native"
		if wrapped {
			name = "module"
		}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if wrapped {
					if _, e := Connector(cfg, Dependencies{ConnConfig: prepared}); e != nil {
						b.Fatal(e)
					}
				} else {
					_ = stdlib.GetConnector(*prepared.Copy())
				}
			}
		})
	}
}
