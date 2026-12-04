package kinesis

import (
	"errors"
	"testing"
)

func TestDecodeRecord(t *testing.T) {
	type change struct {
		Quantity int `json:"quantity"`
	}
	record, err := DecodeRecord[change]([]byte(`{"quantity":3}`), "42", Position{Shard: "s", Sequence: "1"})
	if err != nil || record.Value.Quantity != 3 || record.Key != "42" || record.Position.Sequence != "1" {
		t.Fatalf("record = %+v, %v", record, err)
	}
	if _, err := DecodeRecord[change]([]byte(`{"quantity":"wrong"}`), "", Position{}); !errors.Is(err, ErrInvalidRecord) {
		t.Fatal(err)
	}
}

func FuzzDecode(f *testing.F) {
	f.Add([]byte(`{"quantity":3}`))
	f.Add([]byte(`null`))
	f.Add([]byte(`{"_go_engine_kinesis_v1":{"headers":{"traceparent":"parent"},"value":{"quantity":3}}}`))
	f.Fuzz(func(t *testing.T, payload []byte) {
		_, _ = DecodeRecord[struct{ Quantity int }](payload, "order", Position{})
	})
}

func TestRecordHeaders(t *testing.T) {
	headers := map[string]string{"traceparent": "00-12345678901234567890123456789012-1234567890123456-01"}
	payload, err := encodeRecord([]byte(`{"quantity":3}`), headers)
	if err != nil {
		t.Fatal(err)
	}
	record, err := DecodeRecord[struct{ Quantity int }](payload, "42", Position{})
	if err != nil || record.Value.Quantity != 3 || record.Headers["traceparent"] != headers["traceparent"] {
		t.Fatalf("record = %+v, %v", record, err)
	}
	if _, err := DecodeRecord[any]([]byte(`{"_go_engine_kinesis_v1":{"headers":{"traceparent":42},"value":1}}`), "42", Position{}); !errors.Is(err, ErrInvalidRecord) {
		t.Fatalf("malformed carrier error = %v", err)
	}
}
