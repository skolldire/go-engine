// Package pgvector implements cosine search with PostgreSQL and the pgvector extension.
package pgvector

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"strings"

	"github.com/skolldire/go-engine/vector"
)

// Config selects a preprovisioned table and its vector dimension.
type Config struct {
	Table     string
	Dimension int
}

// DefaultConfig selects the embeddings table.
func DefaultConfig() Config { return Config{Table: "embeddings"} }

var name = regexp.MustCompile(`^[a-z_][a-z_0-9]{0,62}$`)

// Validate checks the table identifier before interpolation.
func (c Config) Validate() error {
	if !name.MatchString(c.Table) || c.Dimension < 1 || c.Dimension > 4096 {
		return vector.ErrInvalidInput
	}
	return nil
}

// Client borrows the caller's SQL connection pool.
type Client struct {
	db    *sql.DB
	cfg   Config
	table string
}

// New uses the existing pool without provisioning extensions or tables.
func New(db *sql.DB, cfg Config) (*Client, error) {
	if db == nil {
		return nil, vector.ErrInvalidInput
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Client{db, cfg, `"` + cfg.Table + `"`}, nil
}

var _ vector.Store = (*Client)(nil)

func literal(values []float32) string {
	var b strings.Builder
	b.WriteByte('[')
	for i, v := range values {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.FormatFloat(float64(v), 'g', -1, 32))
	}
	b.WriteByte(']')
	return b.String()
}

func metadataJSON(m map[string]string) (string, error) {
	if m == nil {
		return "{}", nil
	}
	data, err := json.Marshal(m)
	return string(data), err
}

func (c *Client) statement(template string) string {
	return strings.Replace(template, "{{table}}", c.table, 1)
}

// Put inserts or replaces an embedding and its metadata.
func (c *Client) Put(ctx context.Context, e vector.Entry) error {
	if err := errors.Join(vector.ValidateKey(e.Key), vector.ValidateVector(e.Values, c.cfg.Dimension), vector.ValidateMetadata(e.Metadata)); err != nil {
		return err
	}
	raw, err := metadataJSON(e.Metadata)
	if err != nil {
		return err
	}
	_, err = c.db.ExecContext(ctx, c.statement("INSERT INTO {{table}} (id, embedding, metadata) VALUES ($1, $2::vector, $3::jsonb) ON CONFLICT (id) DO UPDATE SET embedding=EXCLUDED.embedding, metadata=EXCLUDED.metadata"), e.Key, literal(e.Values), raw)
	return err
}

// Query returns nearest matches in ascending cosine distance.
func (c *Client) Query(ctx context.Context, q vector.Query) ([]vector.Hit, error) {
	limit, err := q.Validate(c.cfg.Dimension)
	if err != nil {
		return nil, err
	}
	filter, err := metadataJSON(q.Equals)
	if err != nil {
		return nil, err
	}
	rows, err := c.db.QueryContext(ctx, c.statement("SELECT id, embedding <=> $1::vector AS distance, metadata FROM {{table}} WHERE metadata @> $2::jsonb ORDER BY distance, id LIMIT $3"), literal(q.Values), filter, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := make([]vector.Hit, 0, limit)
	for rows.Next() {
		var hit vector.Hit
		var raw []byte
		if err := rows.Scan(&hit.Key, &hit.Distance, &raw); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(raw, &hit.Metadata); err != nil {
			return nil, err
		}
		out = append(out, hit)
	}
	return out, rows.Err()
}

// Delete removes the vector with the given key.
func (c *Client) Delete(ctx context.Context, key string) error {
	if err := vector.ValidateKey(key); err != nil {
		return err
	}
	_, err := c.db.ExecContext(ctx, c.statement("DELETE FROM {{table}} WHERE id=$1"), key)
	return err
}
