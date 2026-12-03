package mysql

import (
	"errors"
	"testing"
	"time"

	native "github.com/go-sql-driver/mysql"
)

func TestConnector(t *testing.T) {
	d := Dependencies{}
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

func TestCharsetAndUTC(t *testing.T) {
	c := DefaultConfig()
	c.Host = "localhost"
	c.Database = "db"
	c.Username = "user"
	c.Charset = "latin1"
	if e := c.Validate(); e != nil {
		t.Fatal(e)
	}
	c.Charset = "utf8mb4;SELECT"
	if c.Validate() == nil {
		t.Fatal("unsafe charset")
	}
	c.Charset = "utf8mb4"
	c.Timezone = "Europe/Madrid"
	if c.Validate() == nil {
		t.Fatal("zone files forbidden")
	}
}

func BenchmarkConnector(b *testing.B) {
	cfg := DefaultConfig()
	cfg.Host = "localhost"
	cfg.Database = "db"
	cfg.Username = "user"
	cfg.TLSMode = "disable"
	base := native.NewConfig()
	base.Logger = quietLogger{}
	base.Net = "tcp"
	base.Addr = "localhost:3306"
	base.User = "user"
	base.DBName = "db"
	base.Timeout = cfg.ConnectTimeout
	base.ParseTime = true
	base.Loc = time.UTC
	base.Params = map[string]string{"time_zone": "'+00:00'"}
	if e := base.Apply(native.Charset(cfg.Charset, "")); e != nil {
		b.Fatal(e)
	}
	for _, wrapped := range []bool{false, true} {
		name := "native"
		if wrapped {
			name = "module"
		}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if wrapped {
					if _, e := Connector(cfg, Dependencies{}); e != nil {
						b.Fatal(e)
					}
				} else {
					if _, e := native.NewConnector(base); e != nil {
						b.Fatal(e)
					}
				}
			}
		})
	}
}

func TestFlavorCapabilities(t *testing.T) {
	for _, flavor := range []string{"mysql", "mariadb"} {
		caps, e := Capabilities(flavor)
		if e != nil || caps.Placeholder != "?" || caps.Returning {
			t.Fatal(caps, e)
		}
	}
	if _, e := Capabilities("unknown"); !errors.Is(e, ErrInvalidConfig) {
		t.Fatal(e)
	}
}
