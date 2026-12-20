package main

import (
	"bytes"
	"errors"
	"net/http"
	"strings"
	"text/template"

	"github.com/skolldire/go-engine/llm"
)

// Render only trusted instructions. User text never becomes template source.
func prompt(instructions *template.Template, params map[string]string, user string) (llm.ChatRequest, error) {
	var system bytes.Buffer
	if instructions == nil || instructions.Execute(&system, params) != nil {
		return llm.ChatRequest{}, errors.New("invalid prompt parameters")
	}
	req := llm.ChatRequest{Messages: []llm.Message{{Role: llm.RoleSystem, Text: system.String()}, {Role: llm.RoleUser, Text: user}}}
	return req, req.Validate()
}

// This consumer accepts inline PDFs only. A matching signature cannot
// establish file safety or replace a document parser.
func document(part llm.Part) error {
	if part.URI != "" || part.MIME != "application/pdf" || len(part.Data) > 4500*1024 || http.DetectContentType(part.Data) != part.MIME || strings.TrimSpace(part.Name) == "" {
		return llm.ErrInvalidInput
	}
	return nil
}
