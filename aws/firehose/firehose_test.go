package firehose

import (
	"errors"
	"strings"
	"testing"

	"github.com/skolldire/go-engine/aws/core"
)

func TestEncodeRecord(t *testing.T) {
	raw, err := encode(map[string]string{"event": "order.saved"})
	if err != nil || string(raw) != "{\"event\":\"order.saved\"}\n" {
		t.Fatalf("record %q: %v", raw, err)
	}
	for _, value := range []any{nil, mathInvalid{}, strings.Repeat("x", maxRecordBytes)} {
		if _, err := encode(value); !errors.Is(err, core.ErrInvalidInput) {
			t.Fatal(err)
		}
	}
}

type mathInvalid struct{ Callback func() }

func FuzzEncode(f *testing.F) {
	f.Add("order.saved")
	f.Add("one\ntwo")
	f.Fuzz(func(t *testing.T, value string) {
		body, err := encode(value)
		if err == nil && (len(body) > maxRecordBytes || strings.Count(string(body), "\n") != 1) {
			t.Fatalf("invalid NDJSON framing")
		}
	})
}
