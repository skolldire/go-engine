package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/skolldire/go-engine/aws/dynamodbstreams"
	"github.com/skolldire/go-engine/presets/httpapi"
	"github.com/skolldire/go-engine/validation"
)

type streamOrder struct {
	ID       string `json:"id" dynamo:"pk" dynamodbav:"id"`
	SKU      string `json:"sku" dynamodbav:"sku"`
	Quantity int    `json:"quantity" dynamodbav:"quantity"`
}

type streamOrderWriter interface {
	Put(context.Context, streamOrder) error
}

type streamProjection struct {
	db        *sql.DB
	orders    streamOrderWriter
	changes   *dynamodbstreams.Client
	validator validation.Validator
}

func newStreamProjection(ctx context.Context, db *sql.DB, orders streamOrderWriter, changes *dynamodbstreams.Client, validator validation.Validator) (streamProjection, error) {
	_, err := db.ExecContext(ctx, `
 CREATE TABLE IF NOT EXISTS dynamo_order_projection (order_id TEXT PRIMARY KEY, payload BLOB NOT NULL);
 CREATE TABLE IF NOT EXISTS dynamo_order_checkpoints (
  stream_arn TEXT NOT NULL, shard TEXT NOT NULL, sequence TEXT NOT NULL, PRIMARY KEY(stream_arn,shard)
 );`)
	return streamProjection{db: db, orders: orders, changes: changes, validator: validator}, err
}

func (p streamProjection) run(ctx context.Context) error {
	return dynamodbstreams.Consume(ctx, p.changes, sqlCheckpoints{p.db}, p.apply)
}

func (p streamProjection) apply(ctx context.Context, change dynamodbstreams.Change[streamOrder]) error {
	// A repeated delivery of the last uncheckpointed record assigns the same value.
	body, err := json.Marshal(change)
	if err != nil {
		return err
	}
	_, err = p.db.ExecContext(ctx, `INSERT INTO dynamo_order_projection (order_id,payload) VALUES (?,?)
 ON CONFLICT(order_id) DO UPDATE SET payload=excluded.payload`, change.Key.ID, body)
	return err
}

func (p streamProjection) routes() []httpapi.Route {
	return []httpapi.Route{
		{Method: http.MethodPut, Pattern: "/orders/dynamo/{id}", Handler: http.HandlerFunc(p.put)},
		{Method: http.MethodGet, Pattern: "/orders/dynamo/{id}/projection", Handler: http.HandlerFunc(p.get)},
	}
}

func (p streamProjection) put(w http.ResponseWriter, r *http.Request) {
	order, err := decodeOrder(w, r, p.validator)
	if err != nil {
		http.Error(w, "invalid order", http.StatusBadRequest)
		return
	}
	id := r.PathValue("id")
	if err := p.orders.Put(r.Context(), streamOrder{ID: id, SKU: order.SKU, Quantity: order.Quantity}); err != nil {
		http.Error(w, "DynamoDB order storage unavailable", http.StatusBadGateway)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (p streamProjection) get(w http.ResponseWriter, r *http.Request) {
	var body []byte
	err := p.db.QueryRowContext(r.Context(), `SELECT payload FROM dynamo_order_projection WHERE order_id=?`, r.PathValue("id")).Scan(&body)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		http.NotFound(w, r)
		return
	case err != nil:
		http.Error(w, "order projection unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(body)
}

type sqlCheckpoints struct{ db *sql.DB }

func (s sqlCheckpoints) Load(ctx context.Context, arn, shard string) (string, error) {
	var seq string
	err := s.db.QueryRowContext(ctx, `SELECT sequence FROM dynamo_order_checkpoints WHERE stream_arn=? AND shard=?`, arn, shard).Scan(&seq)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return seq, err
}

func (s sqlCheckpoints) Save(ctx context.Context, arn, shard, seq string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO dynamo_order_checkpoints (stream_arn,shard,sequence) VALUES (?,?,?)
 ON CONFLICT(stream_arn,shard) DO UPDATE SET sequence=excluded.sequence`, arn, shard, seq)
	return err
}
