package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/kms"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/kms"
)

func provisionNoteKey(t *testing.T, ctx context.Context, session *core.Session, alias string) *kms.Client {
	t.Helper()
	native := sdk.NewFromConfig(session.Raw())
	key, err := native.CreateKey(ctx, &sdk.CreateKeyInput{})
	if err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := native.ScheduleKeyDeletion(ctx, &sdk.ScheduleKeyDeletionInput{KeyId: key.KeyMetadata.KeyId, PendingWindowInDays: aws.Int32(7)})
		return err
	})
	if _, err := native.CreateAlias(ctx, &sdk.CreateAliasInput{AliasName: aws.String(alias), TargetKeyId: key.KeyMetadata.KeyId}); err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := native.DeleteAlias(ctx, &sdk.DeleteAliasInput{AliasName: aws.String(alias)})
		return err
	})
	cipher, err := kms.New(session, kms.Config{Alias: alias})
	if err != nil {
		t.Fatal(err)
	}
	return cipher
}

func checkOrderNotes(t *testing.T, ctx context.Context, db *sql.DB, cipher *kms.Client, request func(method, path, payload string) (int, http.Header, string)) {
	t.Helper()
	const path = "/orders/notes/42"
	const note = "private delivery instructions for order 42"
	if status, _, _ := request(http.MethodPut, path, `{"note":"`+note+`"}`); status != http.StatusNoContent {
		t.Fatalf("save encrypted note: HTTP %d", status)
	}
	var ciphertext []byte
	if err := db.QueryRowContext(ctx, `SELECT ciphertext FROM order_notes WHERE order_id = ?`, "42").Scan(&ciphertext); err != nil {
		t.Fatal(err)
	}
	if len(ciphertext) == 0 || bytes.Contains(ciphertext, []byte(note)) {
		t.Fatal("SQLite did not store an opaque ciphertext")
	}
	status, header, body := request(http.MethodGet, path, "")
	var got orderNote
	if err := json.Unmarshal([]byte(body), &got); err != nil || status != http.StatusOK || got.Text != note || header.Get("Cache-Control") != "no-store" {
		t.Fatalf("read order note: HTTP %d, decoded correctly = %t, JSON error = %v", status, got.Text == note, err)
	}
	if plaintext, err := cipher.Decrypt(ctx, ciphertext, noteContext("43")); !errors.Is(err, kms.ErrInvalidCiphertext) || len(plaintext) != 0 {
		t.Fatalf("wrong order context: unexpected plaintext = %t, error = %v", len(plaintext) != 0, err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO order_notes (order_id, ciphertext)
  SELECT ?, ciphertext FROM order_notes WHERE order_id = ?`, "43", "42"); err != nil {
		t.Fatal(err)
	}
	if status, _, body := request(http.MethodGet, "/orders/notes/43", ""); status != http.StatusBadGateway || strings.Contains(body, note) {
		t.Fatalf("read note copied to another order: HTTP %d, exposed plaintext = %t", status, strings.Contains(body, note))
	}
}
