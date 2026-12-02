package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/presets/httpapi"
	"github.com/skolldire/go-engine/validation"
)

type noteCipher interface {
	Encrypt(context.Context, []byte, map[string]string) ([]byte, error)
	Decrypt(context.Context, []byte, map[string]string) ([]byte, error)
}

type orderNotes struct {
	db        *sql.DB
	cipher    noteCipher
	validator validation.Validator
}

type orderNote struct {
	Text string `json:"note" validate:"required"`
}

func noteRoutes(ctx context.Context, db *sql.DB, cipher noteCipher, validator validation.Validator) ([]httpapi.Route, error) {
	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS order_notes (order_id TEXT PRIMARY KEY, ciphertext BLOB NOT NULL)`); err != nil {
		return nil, err
	}
	notes := orderNotes{db: db, cipher: cipher, validator: validator}
	const path = "/orders/notes/{id}"
	return []httpapi.Route{
		{Method: http.MethodPut, Pattern: path, Handler: http.HandlerFunc(notes.put)},
		{Method: http.MethodGet, Pattern: path, Handler: http.HandlerFunc(notes.get)},
	}, nil
}

func noteContext(orderID string) map[string]string {
	return map[string]string{"purpose": "order-note", "order_id": orderID}
}

func (n orderNotes) put(w http.ResponseWriter, r *http.Request) {
	var note orderNote
	if err := decodeRequest(w, r, n.validator, &note); err != nil {
		http.Error(w, "invalid note", http.StatusBadRequest)
		return
	}
	id := r.PathValue("id")
	ciphertext, err := n.cipher.Encrypt(r.Context(), []byte(note.Text), noteContext(id))
	switch {
	case errors.Is(err, core.ErrInvalidInput):
		http.Error(w, "invalid note", http.StatusBadRequest)
		return
	case err != nil:
		http.Error(w, "note encryption unavailable", http.StatusBadGateway)
		return
	}
	if _, err := n.db.ExecContext(r.Context(), `INSERT INTO order_notes (order_id, ciphertext) VALUES (?, ?)
  ON CONFLICT (order_id) DO UPDATE SET ciphertext = excluded.ciphertext`, id, ciphertext); err != nil {
		http.Error(w, "note storage unavailable", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (n orderNotes) get(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	id := r.PathValue("id")
	var ciphertext []byte
	err := n.db.QueryRowContext(r.Context(), `SELECT ciphertext FROM order_notes WHERE order_id = ?`, id).Scan(&ciphertext)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		http.NotFound(w, r)
		return
	case err != nil:
		http.Error(w, "note storage unavailable", http.StatusServiceUnavailable)
		return
	}
	plaintext, err := n.cipher.Decrypt(r.Context(), ciphertext, noteContext(id))
	if err != nil {
		http.Error(w, "note could not be decrypted", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(orderNote{Text: string(plaintext)})
}
