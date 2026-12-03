package gorm

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"runtime/pprof"
	"testing"

	native "gorm.io/gorm"
	"gorm.io/gorm/callbacks"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"
)

type stubDialector struct {
	db *sql.DB
}

func (d *stubDialector) Name() string { return "stub" }
func (d *stubDialector) Initialize(db *native.DB) error {
	db.ConnPool = d.db
	callbacks.RegisterDefaultCallbacks(db, &callbacks.Config{})
	return nil
}
func (*stubDialector) Migrator(*native.DB) native.Migrator { return nil }
func (*stubDialector) DataTypeOf(*schema.Field) string     { return "" }
func (*stubDialector) DefaultValueOf(*schema.Field) clause.Expression {
	return clause.Expr{}
}
func (*stubDialector) BindVarTo(clause.Writer, *native.Statement, any) {}
func (*stubDialector) QuoteTo(clause.Writer, string)                   {}
func (*stubDialector) Explain(query string, _ ...any) string           { return query }

type connector struct{ native *connection }

func (c connector) Connect(context.Context) (driver.Conn, error) { return c.native, nil }
func (connector) Driver() driver.Driver                          { return nil }

type connection struct {
	pingErr error
	closed  bool
}

func (*connection) Prepare(string) (driver.Stmt, error) { return nil, driver.ErrSkip }
func (c *connection) Close() error                      { c.closed = true; return nil }
func (*connection) Begin() (driver.Tx, error)           { return nil, driver.ErrSkip }
func (c *connection) Ping(context.Context) error        { return c.pingErr }

func TestOpen(t *testing.T) {
	conn := &connection{}
	p := sql.OpenDB(connector{native: conn})
	cfg := DefaultConfig()
	cfg.Pool.MaxOpen = 3
	cfg.Pool.MaxIdle = 1
	c, err := Open(t.Context(), cfg, &stubDialector{p})
	if err != nil {
		t.Fatal(err)
	}
	if p.Stats().MaxOpenConnections != 3 || c.DB().ConnPool != p {
		t.Fatal("pool settings were not applied")
	}
	if err := c.Close(); err != nil || !conn.closed {
		t.Fatalf("owned pool did not close: %v", err)
	}
}

func TestOpenPingFailureClosesPool(t *testing.T) {
	cause := errors.New("startup probe failed")
	conn := &connection{pingErr: cause}
	p := sql.OpenDB(connector{native: conn})
	_, err := Open(t.Context(), DefaultConfig(), &stubDialector{p})
	if !errors.Is(err, cause) || !conn.closed {
		t.Fatalf("startup error or cleanup lost: %v", err)
	}
}

func TestInvalidDialector(t *testing.T) {
	var d *stubDialector
	_, err := Open(t.Context(), DefaultConfig(), d)
	if !errors.Is(err, ErrInvalidCall) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func FuzzTablePrefix(f *testing.F) {
	f.Add("orders_")
	f.Add("oops.bad")
	f.Fuzz(func(t *testing.T, prefix string) {
		cfg := DefaultConfig()
		cfg.TablePrefix = prefix
		if err := cfg.Validate(); err != nil && !errors.Is(err, ErrInvalidConfig) {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}

func TestNoGoroutineLeaks(t *testing.T) {
	for range 10 {
		p := sql.OpenDB(connector{native: &connection{}})
		c, err := Open(t.Context(), DefaultConfig(), &stubDialector{p})
		if err != nil {
			t.Fatal(err)
		}
		if err := c.Close(); err != nil {
			t.Fatal(err)
		}
	}
	var report bytes.Buffer
	profile := pprof.Lookup("goroutineleak")
	if profile == nil {
		t.Fatal("goroutineleak profile unavailable")
	}
	if err := profile.WriteTo(&report, 1); err != nil {
		t.Fatal(err)
	}
	if profile.Count() != 0 {
		t.Fatal(report.String())
	}
}

func TestTransactionRejectsCancelledContext(t *testing.T) {
	pool := sql.OpenDB(connector{native: &connection{}})
	c, err := Open(t.Context(), DefaultConfig(), &stubDialector{pool})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	err = c.Transaction(ctx, func(*native.DB) error {
		t.Fatal("callback ran with a cancelled context")
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("missing cancellation: %v", err)
	}
}
