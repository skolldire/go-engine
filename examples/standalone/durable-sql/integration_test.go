package durablesql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path"
	"runtime/pprof"
	"strings"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/skolldire/go-engine/database/atomic"
	"github.com/skolldire/go-engine/idempotency"
	idemmysql "github.com/skolldire/go-engine/idempotency/mysql"
	idempg "github.com/skolldire/go-engine/idempotency/postgres"
	"github.com/skolldire/go-engine/inbox"
	inboxmysql "github.com/skolldire/go-engine/inbox/mysql"
	inboxpg "github.com/skolldire/go-engine/inbox/postgres"
	"github.com/skolldire/go-engine/outbox"
	outboxmysql "github.com/skolldire/go-engine/outbox/mysql"
	outboxpg "github.com/skolldire/go-engine/outbox/postgres"
)

type idemStore interface {
	idempotency.Store
	Cleanup(context.Context, int) (int64, error)
}

type dialect struct {
	name, driver, dsnEnv string
	idem                 func(atomic.DBTX) (idemStore, error)
	inbox                func(atomic.DBTX) (inbox.Store, error)
	writer               func(atomic.DBTX) (outbox.Writer, error)
	store                func(*atomic.Pool) (outbox.Store, error)
}

func TestDurableSQL(t *testing.T) {
	for _, d := range []dialect{
		{
			name: "postgres", driver: "pgx", dsnEnv: "GO_ENGINE_TEST_POSTGRES_DSN",
			idem: func(tx atomic.DBTX) (idemStore, error) {
				cfg := idempg.DefaultConfig()
				cfg.Retention = time.Hour
				cfg.MaxResponseBytes = 32
				return idempg.New(tx, cfg)
			},
			inbox: func(tx atomic.DBTX) (inbox.Store, error) {
				cfg := inboxpg.DefaultConfig()
				cfg.Retention = time.Hour
				return inboxpg.New(tx, cfg)
			},
			writer: func(tx atomic.DBTX) (outbox.Writer, error) {
				cfg := outboxpg.DefaultConfig()
				cfg.MaxEventBytes = 512
				return outboxpg.NewWriter(tx, cfg)
			},
			store: func(p *atomic.Pool) (outbox.Store, error) {
				cfg := outboxpg.DefaultStoreConfig()
				cfg.LeaseDuration = time.Minute
				return outboxpg.NewStore(p, cfg)
			},
		},
		{
			name: "mysql", driver: "mysql", dsnEnv: "GO_ENGINE_TEST_MYSQL_DSN",
			idem: func(tx atomic.DBTX) (idemStore, error) {
				cfg := idemmysql.DefaultConfig()
				cfg.Retention = time.Hour
				cfg.MaxResponseBytes = 32
				return idemmysql.New(tx, cfg)
			},
			inbox: func(tx atomic.DBTX) (inbox.Store, error) {
				cfg := inboxmysql.DefaultConfig()
				cfg.Retention = time.Hour
				return inboxmysql.New(tx, cfg)
			},
			writer: func(tx atomic.DBTX) (outbox.Writer, error) {
				cfg := outboxmysql.DefaultConfig()
				cfg.MaxEventBytes = 512
				return outboxmysql.NewWriter(tx, cfg)
			},
			store: func(p *atomic.Pool) (outbox.Store, error) {
				cfg := outboxmysql.DefaultStoreConfig()
				cfg.LeaseDuration = time.Minute
				return outboxmysql.NewStore(p, cfg)
			},
		},
	} {
		t.Run(d.name, func(t *testing.T) {
			dsn := os.Getenv(d.dsnEnv)
			if dsn == "" {
				t.Skipf("set %s to connect to a disposable SQL test database", d.dsnEnv)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()
			db, err := sql.Open(d.driver, dsn)
			check(t, err)
			defer func() { check(t, db.Close()) }()
			pool, err := atomic.Borrow(db)
			check(t, err)
			for _, table := range []string{"idempotency_keys", "inbox", "outbox", "business"} {
				_, err = db.ExecContext(ctx, "DROP TABLE IF EXISTS "+table)
				check(t, err)
			}
			for _, m := range []string{"idempotency", "inbox", "outbox"} {
				data, err := fs.ReadFile(os.DirFS("../../.."), path.Join(m, d.name, "schema.sql"))
				check(t, err)
				for statement := range strings.SplitSeq(string(data), ";") {
					if strings.TrimSpace(statement) == "" {
						continue
					}
					_, err := db.ExecContext(ctx, statement)
					check(t, err)
				}
			}
			_, err = db.ExecContext(ctx, "CREATE TABLE business (id INT PRIMARY KEY)")
			check(t, err)
			t.Run("idempotency", func(t *testing.T) { testIdempotency(t, ctx, pool, d.idem) })
			t.Run("inbox", func(t *testing.T) { testInbox(t, ctx, pool, d.inbox) })
			t.Run("outbox", func(t *testing.T) { testOutbox(t, ctx, pool, d.writer, d.store) })
		})
	}
}

func testIdempotency(t *testing.T, ctx context.Context, pool *atomic.Pool, newStore func(atomic.DBTX) (idemStore, error)) {
	t.Helper()
	req := idempotency.Request{Scope: "checkout", Key: "a", Fingerprint: "v1:request"}
	rollback := errors.New("rollback")
	err := pool.Tx(ctx, nil, func(ctx context.Context, tx *sql.Tx) error {
		store, err := newStore(tx)
		check(t, err)
		claim, err := store.Claim(ctx, req)
		check(t, err)
		if !claim.Acquired {
			t.Fatal("initial claim not acquired")
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal(err)
	}

	check(t, pool.Tx(ctx, nil, func(ctx context.Context, tx *sql.Tx) error {
		store, err := newStore(tx)
		check(t, err)
		claim, err := store.Claim(ctx, req)
		check(t, err)
		if claim.Token == "" || !claim.Acquired {
			t.Fatal("rollback did not release claim")
		}
		_, err = store.Claim(ctx, req)
		if !errors.Is(err, idempotency.ErrInProgress) {
			t.Fatal(err)
		}
		if err := store.Complete(ctx, claim.Token, make([]byte, 33)); !errors.Is(err, idempotency.ErrResponseTooLarge) {
			t.Fatal(err)
		}
		check(t, store.Complete(ctx, claim.Token, []byte("response")))
		if err := store.Complete(ctx, claim.Token, nil); !errors.Is(err, idempotency.ErrStaleOwner) {
			t.Fatal(err)
		}
		req.Key = "A"
		other, err := store.Claim(ctx, req)
		check(t, err)
		if !other.Acquired {
			t.Fatal("keys must compare bytewise")
		}
		return store.MarkUncertain(ctx, other.Token)
	}))

	check(t, pool.Tx(ctx, nil, func(ctx context.Context, tx *sql.Tx) error {
		store, err := newStore(tx)
		check(t, err)
		req.Key = "a"
		replay, err := store.Claim(ctx, req)
		check(t, err)
		if replay.Acquired || replay.Token != "" || string(replay.Record.Response) != "response" || replay.Record.Version != 2 {
			t.Fatalf("unexpected replay %+v", replay)
		}
		req.Fingerprint = "conflict"
		_, err = store.Lookup(ctx, req)
		if !errors.Is(err, idempotency.ErrConflict) {
			t.Fatal(err)
		}
		req.Key, req.Fingerprint = "A", "v1:request"
		_, err = store.Claim(ctx, req)
		if !errors.Is(err, idempotency.ErrUncertain) {
			t.Fatal(err)
		}
		_, err = tx.ExecContext(ctx, "UPDATE idempotency_keys SET expires_us=0")
		check(t, err)
		n, err := store.Cleanup(ctx, 1)
		check(t, err)
		if n != 1 {
			t.Fatalf("cleanup deleted %d rows", n)
		}
		record, err := store.Lookup(ctx, req)
		check(t, err)
		if record.State != idempotency.StateUncertain {
			t.Fatal(record.State)
		}
		return nil
	}))
}

func testInbox(t *testing.T, ctx context.Context, pool *atomic.Pool, newStore func(atomic.DBTX) (inbox.Store, error)) {
	t.Helper()
	rollback := errors.New("rollback")
	accept := func(result error) error {
		return pool.Tx(ctx, nil, func(ctx context.Context, tx *sql.Tx) error {
			store, err := newStore(tx)
			check(t, err)
			fresh, err := store.Accept(ctx, "billing", "event", "v1")
			check(t, err)
			if !fresh {
				t.Fatal("expected fresh event")
			}
			_, err = tx.ExecContext(ctx, "INSERT INTO business (id) VALUES (1)")
			check(t, err)
			return result
		})
	}
	if err := accept(rollback); !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	check(t, accept(nil))
	check(t, pool.Tx(ctx, nil, func(ctx context.Context, tx *sql.Tx) error {
		store, err := newStore(tx)
		check(t, err)
		fresh, err := store.Accept(ctx, "billing", "event", "v1")
		check(t, err)
		if fresh {
			t.Fatal("duplicate event accepted")
		}
		_, err = store.Accept(ctx, "billing", "event", "different")
		if !errors.Is(err, inbox.ErrConflict) {
			t.Fatal(err)
		}
		return nil
	}))
}

func testOutbox(t *testing.T, ctx context.Context, pool *atomic.Pool, newWriter func(atomic.DBTX) (outbox.Writer, error), newStore func(*atomic.Pool) (outbox.Store, error)) {
	t.Helper()
	evt := outbox.Event{ID: "a", Topic: "orders", Key: "k", Sequence: math.MaxUint64, Headers: map[string]string{"trace": "tr"}}
	payload := struct {
		ID int `json:"id"`
	}{42}
	rollback := errors.New("rollback")
	store, err := newStore(pool)
	check(t, err)
	err = pool.Tx(ctx, nil, func(ctx context.Context, tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO business (id) VALUES (42)")
		check(t, err)
		writer, err := newWriter(tx)
		check(t, err)
		check(t, outbox.AppendJSON(ctx, writer, evt, payload))
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	items, err := store.Claim(ctx, 10)
	check(t, err)
	if len(items) != 0 {
		t.Fatal("uncommitted event became visible")
	}
	var count int
	check(t, pool.DB().QueryRowContext(ctx, "SELECT COUNT(*) FROM business WHERE id=42").Scan(&count))
	if count != 0 {
		t.Fatal("uncommitted business change became visible")
	}

	check(t, pool.Tx(ctx, nil, func(ctx context.Context, tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO business (id) VALUES (42)")
		check(t, err)
		writer, err := newWriter(tx)
		check(t, err)
		check(t, outbox.AppendJSON(ctx, writer, evt, payload))
		check(t, outbox.AppendJSON(ctx, writer, evt, payload))
		if err := outbox.AppendJSON(ctx, writer, evt, map[string]int{"id": 43}); !errors.Is(err, outbox.ErrConflict) {
			t.Fatal(err)
		}
		return nil
	}))
	claim := func(attempt int) outbox.Leased {
		t.Helper()
		items, err := store.Claim(ctx, 10)
		check(t, err)
		if len(items) != 1 || items[0].Attempt != attempt || items[0].Event.Sequence != evt.Sequence ||
			items[0].Event.Headers["trace"] != "tr" || items[0].Event.ContentType != "application/json" || string(items[0].Event.Body) != `{"id":42}` {
			t.Fatalf("invalid lease: %+v", items)
		}
		return items[0]
	}
	first := claim(1)
	items, err = store.Claim(ctx, 10)
	check(t, err)
	if len(items) != 0 {
		t.Fatal("live lease was reclaimed")
	}
	_, err = pool.DB().ExecContext(ctx, "UPDATE outbox SET lease_until_us=0")
	check(t, err)
	if err := store.Ack(ctx, first.Token); !errors.Is(err, outbox.ErrLeaseExpired) {
		t.Fatal(err)
	}
	second := claim(2)
	if err := store.Ack(ctx, first.Token); !errors.Is(err, outbox.ErrStaleOwner) {
		t.Fatal(err)
	}
	check(t, store.Fail(ctx, second.Token, outbox.ErrPublishUnknown, time.Now().Add(-time.Minute)))
	third := claim(3)
	check(t, store.Park(ctx, third.Token, outbox.ErrMaxAttempts))
	items, err = store.Claim(ctx, 10)
	check(t, err)
	if len(items) != 0 {
		t.Fatal("parked event was reclaimed")
	}

	evt.ID = "worker"
	check(t, pool.Tx(ctx, nil, func(ctx context.Context, tx *sql.Tx) error {
		writer, err := newWriter(tx)
		if err != nil {
			return err
		}
		return outbox.AppendJSON(ctx, writer, evt, payload)
	}))
	dispatchCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	cfg := outbox.DefaultConfig()
	cfg.BatchSize, cfg.MaxAttempts, cfg.MaxEventBytes = 1, 2, 512
	cfg.LeaseDuration, cfg.LeaseMargin = store.LeaseDuration(), time.Second
	cfg.PublishTimeout, cfg.AckTimeout, cfg.PollInterval = time.Second, time.Second, 5*time.Millisecond
	stopAfterAck := &outboxAckStore{Store: store, stop: cancel}
	err = outbox.Dispatch(dispatchCtx, cfg, outbox.Dependencies{
		Store: stopAfterAck,
		Publisher: outbox.PublisherFunc(func(_ context.Context, event outbox.Event) error {
			if event.ID != evt.ID || string(event.Body) != `{"id":42}` {
				return fmt.Errorf("unexpected dispatched event: %s", event.ID)
			}
			return nil
		}),
		NextAttempt: func(int, error) (time.Time, bool) { return time.Time{}, true },
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("dispatcher stopped without acknowledgement: %v", err)
	}
	var state string
	query := "SELECT state FROM outbox WHERE event_id='worker'"
	check(t, pool.DB().QueryRowContext(ctx, query).Scan(&state))
	if state != "acked" {
		t.Fatalf("dispatch state = %s", state)
	}
}

type outboxAckStore struct {
	outbox.Store
	stop context.CancelFunc
}

func (s *outboxAckStore) Ack(ctx context.Context, token string) error {
	err := s.Store.Ack(ctx, token)
	if err == nil {
		s.stop()
	}
	return err
}

func TestNoLeaks(t *testing.T) {
	profile := pprof.Lookup("goroutineleak")
	if profile == nil || profile.Count() != 0 {
		t.Fatal("goroutineleak profile unavailable or reports a leak")
	}
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
