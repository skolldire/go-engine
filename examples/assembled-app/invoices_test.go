package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/storage"
	"github.com/skolldire/go-engine/aws/textract"
)

//go:embed testdata/invoice.png
var invoiceFixture []byte

func provisionUploadBucket(t *testing.T, ctx context.Context, session *core.Session, name, prefix string) *storage.Client {
	t.Helper()
	archive, err := storage.New(session, storage.Config{Bucket: name}, storage.Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := archive.Raw().CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(name)}); err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		for object, err := range archive.List(ctx, prefix) {
			if err != nil {
				return err
			}
			if err := archive.Delete(ctx, object.Key); err != nil {
				return err
			}
		}
		_, err := archive.Raw().DeleteBucket(ctx, &s3.DeleteBucketInput{Bucket: aws.String(name)})
		return err
	})
	return archive
}

func checkInvoiceUpload(t *testing.T, ctx context.Context, archive *storage.Client, request func(method, path, payload string) (int, http.Header, string)) {
	t.Helper()
	const path = "/invoices"
	if status, _, _ := request(http.MethodPost, path, "not an invoice"); status != http.StatusUnsupportedMediaType {
		t.Fatalf("unexpected response for unsupported media: %d", status)
	}
	status, _, body := request(http.MethodPost, path, string(invoiceFixture))
	var result invoiceResult
	if err := json.Unmarshal([]byte(body), &result); err != nil || status != http.StatusCreated || len(result.Invoices) != 1 {
		t.Fatalf("invoice upload: HTTP %d, body %s, error %v", status, body, err)
	}
	if !strings.HasPrefix(result.ObjectKey, "invoices/") || !strings.HasSuffix(result.ObjectKey, ".png") {
		t.Fatalf("unexpected S3 key %q", result.ObjectKey)
	}
	doc := result.Invoices[0]
	if doc.Index != 1 || doc.Supplier != "Acme Supply" || doc.Date != "2026-12-24" ||
		doc.Total == nil || *doc.Total != (textract.Amount{Text: "USD 35.50", Currency: "USD"}) || len(doc.Items) != 2 {
		t.Fatalf("unexpected invoice: %s", body)
	}
	for index, want := range []struct{ description, quantity, price string }{{"Paper", "2", "USD 25.00"}, {"Pens", "3", "USD 10.50"}} {
		got := doc.Items[index]
		if got.Description != want.description || got.Quantity != want.quantity || got.Price == nil ||
			*got.Price != (textract.Amount{Text: want.price, Currency: "USD"}) {
			t.Fatalf("unexpected invoice line %d: %s", index, body)
		}
	}
	stored, err := archive.Get(ctx, result.ObjectKey)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(stored, invoiceFixture) {
		t.Fatal("S3 object differs from uploaded invoice")
	}
}
