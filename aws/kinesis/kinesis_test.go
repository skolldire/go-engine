package kinesis

import (
	"errors"
	"testing"
)

func TestDecodeRecord(t *testing.T) {
	type change struct {
		Quantity int `json:"quantity"`
	}
	record, err := decode[change]([]byte(`{"quantity":3}`), "42", Position{Shard: "s", Sequence: "1"})
	if err != nil || record.Value.Quantity != 3 || record.Key != "42" || record.Position.Sequence != "1" {
		t.Fatalf("record = %+v, %v", record, err)
	}
	if _, err := decode[change]([]byte(`{"quantity":"wrong"}`), "", Position{}); !errors.Is(err, ErrInvalidRecord) {
		t.Fatal(err)
	}
}

func FuzzDecode(f *testing.F) {
	f.Add([]byte(`{"quantity":3}`))
	f.Add([]byte(`null`))
	f.Fuzz(func(t *testing.T, payload []byte) {
		_, _ = decode[struct{ Quantity int }](payload, "order", Position{})
	})
}
