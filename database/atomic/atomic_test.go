package atomic

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"os"
	"runtime"
	"runtime/pprof"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

type fixture struct {
	commits, rollbacks                        atomic.Int64
	closed                                    atomic.Int64
	commitErr, rollbackErr, pingErr, closeErr error
}
type connector struct{ f *fixture }

func (c connector) Connect(context.Context) (driver.Conn, error) { return &conn{c.f}, nil }
func (c connector) Driver() driver.Driver                        { return drv(c) }

type drv struct{ f *fixture }

func (d drv) Open(string) (driver.Conn, error) { return &conn{d.f}, nil }

type conn struct{ f *fixture }

func (c *conn) Prepare(string) (driver.Stmt, error) { return nil, io.EOF }
func (c *conn) Close() error                        { c.f.closed.Add(1); return c.f.closeErr }
func (c *conn) Begin() (driver.Tx, error)           { return transaction{c.f}, nil }
func (c *conn) Ping(context.Context) error          { return c.f.pingErr }

type transaction struct{ f *fixture }

func (t transaction) Commit() error   { t.f.commits.Add(1); return t.f.commitErr }
func (t transaction) Rollback() error { t.f.rollbacks.Add(1); return t.f.rollbackErr }
func TestTransactions(t *testing.T) {
	sentinel := errors.New("private operation")
	for _, mode := range []string{"success", "failure", "commit", "panic", "goexit"} {
		t.Run(mode, func(t *testing.T) {
			f := &fixture{}
			if mode == "commit" {
				f.commitErr = sentinel
			}
			p, e := Open(context.Background(), DefaultConfig(), connector{f})
			if e != nil {
				t.Fatal(e)
			}
			defer func() { _ = p.Close() }()
			done := make(chan struct{})
			go func() {
				defer close(done)
				defer func() {
					v := recover()
					if mode == "panic" && v != sentinel {
						t.Errorf("panic identity: %v", v)
					}
				}()
				err := p.Tx(context.Background(), nil, func(context.Context, *sql.Tx) error {
					switch mode {
					case "failure":
						return sentinel
					case "panic":
						panic(sentinel)
					case "goexit":
						runtime.Goexit()
					}
					return nil
				})
				if mode == "failure" && err != sentinel {
					t.Error(err)
				}
				if mode == "commit" {
					var ce *CommitError
					if !errors.As(err, &ce) || !ce.OutcomeUnknown {
						t.Error("commit error type lost")
					}
				}
				if mode == "commit" && (!errors.Is(err, ErrCommitOutcomeUnknown) || !errors.Is(err, sentinel)) {
					t.Error(err)
				}
			}()
			<-done
			if mode == "success" || mode == "commit" {
				if f.commits.Load() != 1 {
					t.Fatal(f)
				}
			} else if f.rollbacks.Load() != 1 {
				t.Fatal(f)
			}
		})
	}
}
func TestBorrowAndValidation(t *testing.T) {
	//nolint:staticcheck // Explicit nil-context contract test.
	if _, e := Open(nil, DefaultConfig(), nil); !errors.Is(e, ErrNilContext) {
		t.Fatal(e)
	}
	c := DefaultConfig()
	c.MaxOpen = 0
	var ce *ConfigError
	if !errors.As(c.Validate(), &ce) || ce.Field != "MaxOpen" {
		t.Fatal(ce)
	}
	f := &fixture{}
	db := sql.OpenDB(connector{f})
	defer func() { _ = db.Close() }()
	p, e := Borrow(db)
	if e != nil {
		t.Fatal(e)
	}
	_ = p.Close()
	if e = db.Ping(); e != nil {
		t.Fatal(e)
	}
	if p.DB() != db {
		t.Fatal("different DB")
	}
}
func FuzzConfig(f *testing.F) {
	f.Add(1, 0)
	f.Fuzz(func(t *testing.T, open, idle int) {
		c := DefaultConfig()
		c.MaxOpen = open
		c.MaxIdle = idle
		e := c.Validate()
		if (open > 0 && idle >= 0 && idle <= open) != (e == nil) {
			t.Fatal("validation mismatch")
		}
	})
}
func BenchmarkBorrow(b *testing.B) {
	db := sql.OpenDB(connector{&fixture{}})
	defer func() { _ = db.Close() }()
	b.ReportAllocs()
	for b.Loop() {
		p, e := Borrow(db)
		if e != nil || p.DB() != db {
			b.Fatal(e)
		}
	}
}

func TestStress(t *testing.T) {
	if os.Getenv("DATABASEATOMIC_STRESS") == "" {
		t.Skip("separate stress campaign")
	}
	if testing.Short() {
		t.Skip("stress disabled in short mode")
	}
	p, e := Open(context.Background(), DefaultConfig(), connector{&fixture{}})
	if e != nil {
		t.Fatal(e)
	}
	defer func() { _ = p.Close() }()
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 100 {
				if e := p.Tx(context.Background(), nil, func(context.Context, *sql.Tx) error { return nil }); e != nil {
					t.Error(e)
					return
				}
			}
		})
	}
	wg.Wait()
}
func TestJoinedRollbackError(t *testing.T) {
	a, b := errors.New("callback"), errors.New("rollback")
	f := &fixture{rollbackErr: b}
	p, e := Open(context.Background(), DefaultConfig(), connector{f})
	if e != nil {
		t.Fatal(e)
	}
	defer func() { _ = p.Close() }()
	err := p.Tx(context.Background(), nil, func(context.Context, *sql.Tx) error { return a })
	if !errors.Is(err, a) || !errors.Is(err, b) {
		t.Fatal(err)
	}
}

func TestStartupFailureAndLeaks(t *testing.T) {
	sentinel := errors.New("private ping cause")
	f := &fixture{pingErr: sentinel}
	if _, e := Open(context.Background(), DefaultConfig(), connector{f}); !errors.Is(e, sentinel) {
		t.Fatal(e)
	}
	var report bytes.Buffer
	if e := pprof.Lookup("goroutineleak").WriteTo(&report, 1); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(report.String(), "total 0") {
		t.Fatal(report.String())
	}
}
func TestPoolRetention(t *testing.T) {
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	for range 100 {
		p, e := Open(context.Background(), DefaultConfig(), connector{&fixture{}})
		if e != nil {
			t.Fatal(e)
		}
		if e = p.Close(); e != nil {
			t.Fatal(e)
		}
	}
	runtime.GC()
	runtime.ReadMemStats(&after)
	t.Logf("post-GC allocation before=%d after=%d", before.HeapAlloc, after.HeapAlloc)
	if after.HeapAlloc > before.HeapAlloc+8<<20 {
		t.Fatal("unexpected retained allocation")
	}
}

func BenchmarkTransactions(b *testing.B) {
	for _, wrapped := range []bool{false, true} {
		name := "native"
		if wrapped {
			name = "borrowed-wrapper"
		}
		b.Run(name, func(b *testing.B) {
			db := sql.OpenDB(connector{&fixture{}})
			defer func() { _ = db.Close() }()
			pool, _ := Borrow(db)
			ctx := context.Background()
			b.ReportAllocs()
			for b.Loop() {
				if wrapped {
					if e := pool.Tx(ctx, nil, func(context.Context, *sql.Tx) error { return nil }); e != nil {
						b.Fatal(e)
					}
				} else {
					tx, e := db.BeginTx(ctx, nil)
					if e != nil {
						b.Fatal(e)
					}
					if e = tx.Commit(); e != nil {
						b.Fatal(e)
					}
				}
			}
		})
	}
}

func TestPoolWaitCancellation(t *testing.T) {
	c := DefaultConfig()
	c.MaxOpen = 1
	c.MaxIdle = 1
	p, e := Open(context.Background(), c, connector{&fixture{}})
	if e != nil {
		t.Fatal(e)
	}
	defer func() { _ = p.Close() }()
	held, e := p.DB().Conn(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	defer func() { _ = held.Close() }()
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})
	done := make(chan error, 1)
	var entered atomic.Bool
	go func() {
		close(started)
		done <- p.Tx(ctx, nil, func(context.Context, *sql.Tx) error { entered.Store(true); return nil })
	}()
	<-started
	cancel()
	if e := <-done; !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	if entered.Load() {
		t.Fatal("callback admitted without capacity")
	}
}

func BenchmarkContention(b *testing.B) {
	p, e := Open(context.Background(), DefaultConfig(), connector{&fixture{}})
	if e != nil {
		b.Fatal(e)
	}
	defer func() { _ = p.Close() }()
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if e := p.Tx(context.Background(), nil, func(context.Context, *sql.Tx) error { return nil }); e != nil {
				b.Error(e)
				return
			}
		}
	})
}

func TestOwnedCloseConcurrent(t *testing.T) {
	f := &fixture{}
	p, e := Open(context.Background(), DefaultConfig(), connector{f})
	if e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if e := p.Close(); e != nil {
				t.Error(e)
			}
		})
	}
	wg.Wait()
	if f.closed.Load() != 1 {
		t.Fatal("native connection not closed exactly once", f.closed.Load())
	}
	if e = p.Check(context.Background()); e == nil {
		t.Fatal("closed pool still connected")
	}
}

func FuzzTransactionSequence(f *testing.F) {
	f.Add([]byte{0, 1, 2, 4, 6})
	f.Fuzz(func(t *testing.T, steps []byte) {
		if len(steps) > 16 {
			return
		}
		state := &fixture{}
		p, e := Open(context.Background(), DefaultConfig(), connector{state})
		if e != nil {
			t.Fatal(e)
		}
		defer func() { _ = p.Close() }()
		op, commit, rollback := errors.New("operation"), errors.New("commit"), errors.New("rollback")
		for _, step := range steps {
			state.commitErr = nil
			state.rollbackErr = nil
			if step&1 != 0 {
				state.commitErr = commit
			}
			if step&4 != 0 {
				state.rollbackErr = rollback
			}
			err := p.Tx(context.Background(), nil, func(context.Context, *sql.Tx) error {
				if step&2 != 0 {
					return op
				}
				return nil
			})
			if step&2 != 0 {
				if !errors.Is(err, op) || errors.Is(err, ErrCommitOutcomeUnknown) {
					t.Fatal("callback cause altered")
				}
				if step&4 != 0 && !errors.Is(err, rollback) {
					t.Fatal("rollback cause lost")
				}
			} else if step&1 != 0 {
				if !errors.Is(err, commit) || !errors.Is(err, ErrCommitOutcomeUnknown) {
					t.Fatal("commit cause lost")
				}
			} else if err != nil {
				t.Fatal(err)
			}
		}
	})
}

func TestTimeoutWaitsForCallback(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := DefaultConfig()
		c.OperationTimeout = time.Second
		p, e := Open(context.Background(), c, connector{&fixture{}})
		if e != nil {
			t.Fatal(e)
		}
		defer func() { _ = p.Close() }()
		entered := make(chan struct{})
		gate := make(chan struct{})
		done := make(chan error, 1)
		defer func() {
			select {
			case <-gate:
			default:
				close(gate)
			}
		}()
		go func() {
			done <- p.Tx(context.Background(), nil, func(context.Context, *sql.Tx) error { close(entered); <-gate; return nil })
		}()
		<-entered
		time.Sleep(2 * time.Second)
		select {
		case e := <-done:
			t.Fatal("returned before callback completed", e)
		default:
		}
		close(gate)
		if e := <-done; !errors.Is(e, context.DeadlineExceeded) {
			t.Fatal(e)
		}
	})
}

type functionConnector func(context.Context) (driver.Conn, error)

func (f functionConnector) Connect(ctx context.Context) (driver.Conn, error) { return f(ctx) }
func (f functionConnector) Driver() driver.Driver                            { return nil }
func TestTypedNilConnector(t *testing.T) {
	var function functionConnector
	var pointer *connector
	for _, c := range []driver.Connector{function, pointer} {
		if _, e := Open(context.Background(), DefaultConfig(), c); !errors.Is(e, ErrInvalidCall) {
			t.Fatal("typed nil not rejected", e)
		}
	}
}

func TestStartupAndCleanupCauses(t *testing.T) {
	ping, closeCause := errors.New("ping"), errors.New("close")
	f := &fixture{pingErr: ping, closeErr: closeCause}
	if _, err := Open(context.Background(), DefaultConfig(), connector{f}); !errors.Is(err, ping) || !errors.Is(err, closeCause) {
		t.Fatal("startup cleanup cause lost", err)
	}
}
