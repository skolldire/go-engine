package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestPools(t *testing.T) {
	for _, memory := range []bool{true, false} {
		t.Run(map[bool]string{true: "memory", false: "file"}[memory], func(t *testing.T) {
			c := DefaultConfig()
			c.Path = filepath.Join(t.TempDir(), "data.db")
			if memory {
				c.Path = ":memory:"
			}
			p, e := Open(context.Background(), c)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { _ = p.Close() }()
			db := p.DB()
			if _, e = db.Exec("CREATE TABLE orders (id INTEGER PRIMARY KEY, amount INTEGER)"); e != nil {
				t.Fatal(e)
			}
			if e = p.Tx(context.Background(), nil, func(ctx context.Context, tx *sql.Tx) error {
				_, e := tx.ExecContext(ctx, "INSERT INTO orders VALUES (?,?)", 1, 42)
				return e
			}); e != nil {
				t.Fatal(e)
			}
			sentinel := errors.New("abort")
			e = p.Tx(context.Background(), nil, func(ctx context.Context, tx *sql.Tx) error {
				if _, e := tx.ExecContext(ctx, "INSERT INTO orders VALUES (?,?)", 2, 90); e != nil {
					return e
				}
				return sentinel
			})
			if !errors.Is(e, sentinel) {
				t.Fatal(e)
			}
			var count int
			if e = db.QueryRow("SELECT COUNT(*) FROM orders").Scan(&count); e != nil || count != 1 {
				t.Fatal(count, e)
			}
			if !memory {
				c.ReadOnly = true
				c.TxLock = "deferred"
				c.Pool.MaxOpen = 4
				reader, e := Open(context.Background(), c)
				if e != nil {
					t.Fatal(e)
				}
				defer func() { _ = reader.Close() }()
				if e = reader.DB().QueryRow("SELECT COUNT(*) FROM orders").Scan(&count); e != nil || count != 1 {
					t.Fatal(e)
				}
				if _, e = reader.DB().Exec("INSERT INTO orders VALUES (3,1)"); e == nil {
					t.Fatal("writable reader")
				}
			}
		})
	}
}
func TestConfig(t *testing.T) {
	c := DefaultConfig()
	if c.Validate() == nil {
		t.Fatal("missing path")
	}
	c.Path = ":memory:"
	c.Pool.MaxOpen = 2
	if c.Validate() == nil {
		t.Fatal("multiple writers")
	}
	c.Pool.MaxOpen = 1
	if e := c.Validate(); e != nil {
		t.Fatal(e)
	}
}

func TestBusyTimeoutRange(t *testing.T) {
	const max = math.MaxInt32 * time.Millisecond
	for _, timeout := range []time.Duration{-time.Millisecond, time.Nanosecond, time.Millisecond + time.Nanosecond, max + time.Millisecond} {
		cfg := DefaultConfig()
		cfg.Path = ":memory:"
		cfg.BusyTimeout = timeout
		_, err := Connector(cfg)
		var field *ConfigError
		if !errors.Is(err, ErrInvalidConfig) || !errors.As(err, &field) || field.Field != "BusyTimeout" {
			t.Errorf("Connector with BusyTimeout %v: %v", timeout, err)
		}
	}
	for _, timeout := range []time.Duration{0, time.Millisecond, DefaultConfig().BusyTimeout, max} {
		cfg := DefaultConfig()
		cfg.Path = ":memory:"
		cfg.BusyTimeout = timeout
		pool, err := Open(t.Context(), cfg)
		if err != nil {
			t.Fatalf("Open with BusyTimeout %v: %v", timeout, err)
		}
		var applied int64
		err = pool.DB().QueryRowContext(t.Context(), "PRAGMA busy_timeout").Scan(&applied)
		if closeErr := pool.Close(); closeErr != nil {
			t.Error(closeErr)
		}
		if err != nil || applied != timeout.Milliseconds() {
			t.Errorf("BusyTimeout %v applied as %d milliseconds: %v", timeout, applied, err)
		}
	}
}
func FuzzConfig(f *testing.F) {
	f.Add("test.db", 1, int64(5*time.Second))
	f.Add(":memory:", 1, int64(time.Nanosecond))
	f.Add(":memory:", 1, int64(math.MaxInt32*time.Millisecond))
	f.Fuzz(func(t *testing.T, path string, n int, timeout int64) {
		if len(path) > 1024 {
			return
		}
		c := DefaultConfig()
		c.Path = path
		c.Pool.MaxOpen = n
		c.BusyTimeout = time.Duration(timeout)
		if c.Validate() == nil {
			ms := c.BusyTimeout.Milliseconds()
			if ms < 0 || ms > math.MaxInt32 || time.Duration(ms)*time.Millisecond != c.BusyTimeout {
				t.Fatalf("accepted unrepresentable BusyTimeout: %v", c.BusyTimeout)
			}
		}
	})
}
func BenchmarkConnector(b *testing.B) {
	c := DefaultConfig()
	c.Path = ":memory:"
	b.ReportAllocs()
	for b.Loop() {
		if _, e := Connector(c); e != nil {
			b.Fatal(e)
		}
	}
}

func TestStress(t *testing.T) {
	if os.Getenv("DATABASESQLITE_STRESS") == "" {
		t.Skip("separate stress campaign")
	}
	c := DefaultConfig()
	c.Path = ":memory:"
	p, e := Open(context.Background(), c)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { _ = p.Close() }()
	if _, e = p.DB().Exec("CREATE TABLE counter (n INTEGER)"); e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 50 {
				if e := p.Tx(context.Background(), nil, func(ctx context.Context, tx *sql.Tx) error {
					_, e := tx.ExecContext(ctx, "INSERT INTO counter VALUES (1)")
					return e
				}); e != nil {
					t.Error(e)
					return
				}
			}
		})
	}
	wg.Wait()
	var n int
	if e = p.DB().QueryRow("SELECT COUNT(*) FROM counter").Scan(&n); e != nil || n != 400 {
		t.Fatal(n, e)
	}
}

func BenchmarkTransaction(b *testing.B) {
	for _, wrapper := range []bool{false, true} {
		name := "native"
		if wrapper {
			name = "atomic-wrapper"
		}
		b.Run(name, func(b *testing.B) {
			c := DefaultConfig()
			c.Path = ":memory:"
			p, e := Open(context.Background(), c)
			if e != nil {
				b.Fatal(e)
			}
			defer func() { _ = p.Close() }()
			ctx := context.Background()
			b.ReportAllocs()
			for b.Loop() {
				if wrapper {
					e = p.Tx(ctx, nil, func(context.Context, *sql.Tx) error { return nil })
				} else {
					var tx *sql.Tx
					bounded, cancel := context.WithTimeout(ctx, c.Pool.OperationTimeout)
					tx, e = p.DB().BeginTx(bounded, nil)
					if e == nil {
						e = tx.Commit()
					}
					cancel()
				}
				if e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}

func TestPanicGoexitAndDeadlines(t *testing.T) {
	for _, mode := range []string{"panic", "goexit", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			c := DefaultConfig()
			c.Path = filepath.Join(t.TempDir(), "abnormal.db")
			p, e := Open(context.Background(), c)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { _ = p.Close() }()
			if _, e = p.DB().Exec("CREATE TABLE abnormal (id INTEGER)"); e != nil {
				t.Fatal(e)
			}
			value := &struct{}{}
			done := make(chan struct{})
			go func() {
				defer close(done)
				defer func() {
					got := recover()
					if mode == "panic" && got != value {
						t.Errorf("panic changed: %v", got)
					}
				}()
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				err := p.Tx(ctx, nil, func(ctx context.Context, tx *sql.Tx) error {
					if _, e := tx.ExecContext(ctx, "INSERT INTO abnormal VALUES (1)"); e != nil {
						return e
					}
					switch mode {
					case "panic":
						panic(value)
					case "goexit":
						runtime.Goexit()
					default:
						cancel()
					}
					return nil
				})
				if mode == "cancel" && !errors.Is(err, context.Canceled) {
					t.Error(err)
				}
			}()
			<-done
			{
				var n int
				if e = p.DB().QueryRow("SELECT COUNT(*) FROM abnormal").Scan(&n); e != nil || n != 0 {
					t.Fatal(n, e)
				}
			}
		})
	}
}

func TestRelativeEscapedPath(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	c := DefaultConfig()
	c.Path = "space #literal.db"
	p, e := Open(context.Background(), c)
	if e != nil {
		t.Fatal(e)
	}
	if e = p.Close(); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(filepath.Join(dir, c.Path)); e != nil {
		t.Fatal("literal filename changed", e)
	}
}

func TestAbsolutePathHasNoURIAuthority(t *testing.T) {
	c := DefaultConfig()
	c.Path = "/" + filepath.Join(t.TempDir(), "literal.db")
	p, e := Open(context.Background(), c)
	if e != nil {
		t.Fatal(e)
	}
	if e = p.Close(); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(c.Path); e != nil {
		t.Fatal(e)
	}
}
