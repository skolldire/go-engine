package mail

import (
	"bytes"
	"encoding/base64"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	netmail "net/mail"
	"strings"
	"testing"

	"github.com/skolldire/go-engine/aws/core"
)

func TestEncode(t *testing.T) {
	cfg := DefaultConfig()
	cfg.From = "sender@example.com"
	data, recipients, err := encode(cfg, Email{To: []string{"receiver@example.com"}, Subject: "Order", Text: "The order is ready.", Attachments: []Attachment{{"part.txt", []byte("content")}}})
	if err != nil || len(recipients) != 1 {
		t.Fatal(recipients, err)
	}
	parsed, err := netmail.ReadMessage(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	_, params, err := mime.ParseMediaType(parsed.Header.Get("Content-Type"))
	if err != nil {
		t.Fatal(err)
	}
	reader := multipart.NewReader(parsed.Body, params["boundary"])
	for _, want := range []string{"The order is ready.", "content"} {
		part, err := reader.NextPart()
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(base64.NewDecoder(base64.StdEncoding, part))
		if err != nil || string(content) != want {
			t.Fatal(string(content), err)
		}
	}
}

func TestHeaderInjection(t *testing.T) {
	cfg := DefaultConfig()
	cfg.From = "sender@example.com"
	_, _, err := encode(cfg, Email{To: []string{"receiver@example.com"}, Subject: "Order\r\nBcc: bad@example.com", Text: "body"})
	if !errors.Is(err, core.ErrInvalidInput) || strings.Contains(err.Error(), "bad@example.com") {
		t.Fatal(err)
	}
}
