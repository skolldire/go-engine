package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/skolldire/go-engine/aws/textract"
	"github.com/skolldire/go-engine/presets/httpapi"
)

const invoiceMaxBytes = textract.MaxDocumentBytes

type uploadArchive interface {
	Put(context.Context, string, io.Reader) error
}

type expenseAnalyzer interface {
	AnalyzeExpense(context.Context, string) ([]textract.Invoice, error)
}

type invoiceUpload struct {
	archive  uploadArchive
	analyzer expenseAnalyzer
}

type invoiceResult struct {
	ObjectKey string             `json:"object_key"`
	Invoices  []textract.Invoice `json:"invoices"`
}

func (s invoiceUpload) route() httpapi.Route {
	return httpapi.Route{Method: http.MethodPost, Pattern: "/invoices", Handler: http.HandlerFunc(s.upload)}
}

func (s invoiceUpload) upload(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, invoiceMaxBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "invoice exceeds document size limit", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "could not read invoice", http.StatusBadRequest)
		return
	}
	var extension string
	switch http.DetectContentType(body) {
	case "application/pdf":
		extension = ".pdf"
	case "image/png":
		extension = ".png"
	case "image/jpeg":
		extension = ".jpg"
	default:
		http.Error(w, "upload a PDF, PNG or JPEG invoice", http.StatusUnsupportedMediaType)
		return
	}
	key := "invoices/" + rand.Text() + extension
	if err := s.archive.Put(r.Context(), key, bytes.NewReader(body)); err != nil {
		http.Error(w, "invoice storage unavailable", http.StatusBadGateway)
		return
	}
	invoices, err := s.analyzer.AnalyzeExpense(r.Context(), key)
	if err != nil {
		status := http.StatusBadGateway
		if errors.Is(err, textract.ErrInvalidDocument) {
			status = http.StatusUnprocessableEntity
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(struct {
			ObjectKey string `json:"object_key"`
			Error     string `json:"error"`
		}{key, "invoice extraction failed"})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(invoiceResult{ObjectKey: key, Invoices: invoices})
}
