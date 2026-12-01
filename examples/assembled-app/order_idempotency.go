package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/skolldire/go-engine/idempotency"
	idempotencysqlite "github.com/skolldire/go-engine/idempotency/sqlite"
	"github.com/skolldire/go-engine/outbox"
	outboxsqlite "github.com/skolldire/go-engine/outbox/sqlite"
)

const orderPutScope = "put-order"

func putKey(header http.Header) (string, error) {
	values := header.Values("Idempotency-Key")
	if len(values) == 0 {
		return "", nil
	}
	if len(values) != 1 || values[0] == "" || len(values[0]) > 256 || strings.TrimSpace(values[0]) != values[0] {
		return "", idempotency.ErrInvalidRequest
	}
	return values[0], nil
}

func writeKeyedOrder(ctx context.Context, tx *sql.Tx, key, id string, order orderInput, body []byte) (status int, replayed bool, err error) {
	fingerprint := sha256.Sum256([]byte(id + "\x00" + string(body)))
	store, err := idempotencysqlite.New(tx, idempotencysqlite.DefaultConfig())
	if err != nil {
		return 0, false, err
	}
	claim, err := store.Claim(ctx, idempotency.Request{Scope: orderPutScope, Key: key, Fingerprint: hex.EncodeToString(fingerprint[:])})
	if err != nil {
		return 0, false, err
	}
	if !claim.Acquired {
		status, err := strconv.Atoi(string(claim.Record.Response))
		if err != nil || status != http.StatusNoContent {
			return 0, false, errors.New("invalid stored PUT response")
		}
		return status, true, nil
	}
	if err := writeOrder(ctx, tx, id, order, body); err != nil {
		return 0, false, err
	}
	status = http.StatusNoContent
	return status, false, store.Complete(ctx, claim.Token, strconv.AppendInt(nil, int64(status), 10))
}

func writeOrder(ctx context.Context, tx *sql.Tx, id string, order orderInput, body []byte) error {
	saved, err := tx.ExecContext(ctx, `INSERT INTO orders (id,body) VALUES (?,?)
		ON CONFLICT(id) DO UPDATE SET body=excluded.body WHERE orders.body <> excluded.body`, id, body)
	if err != nil {
		return err
	}
	changed, err := saved.RowsAffected()
	if err != nil || changed == 0 {
		return err
	}
	writer, err := outboxsqlite.NewWriter(tx, outboxsqlite.DefaultConfig())
	if err != nil {
		return err
	}
	eventID := rand.Text()
	return outbox.AppendJSON(ctx, writer, outbox.Event{ID: eventID, Topic: orderSavedType, Key: id},
		orderSaved{EventID: eventID, ID: id, Order: order})
}
