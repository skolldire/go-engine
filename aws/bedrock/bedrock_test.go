package bedrock

import (
	"errors"
	"testing"
)

type result struct {
	Category string `json:"category"`
}

func valid(value result) error {
	if value.Category != "billing" {
		return errors.New("invalid category")
	}
	return nil
}

func TestDecodeTypedResult(t *testing.T) {
	got, err := decode([]byte(`{"category":"billing"}`), valid)
	if err != nil || got.Category != "billing" {
		t.Fatalf("typed response: %+v %v", got, err)
	}
	for _, payload := range []string{`null`, `{}`, `{"category":"other"}`, `{"category":12}`, `{"category":"billing","extra":true}`, `{"category":"billing"} {}`} {
		if _, err := decode([]byte(payload), valid); !errors.Is(err, ErrInvalidResponse) {
			t.Fatalf("accepted %s: %v", payload, err)
		}
	}
}

func FuzzDecode(f *testing.F) {
	f.Add([]byte(`{"category":"billing"}`))
	f.Add([]byte(`null`))
	f.Fuzz(func(t *testing.T, payload []byte) {
		got, err := decode(payload, valid)
		if err == nil && got.Category != "billing" {
			t.Fatalf("invalid accepted category: %q", got.Category)
		}
	})
}
