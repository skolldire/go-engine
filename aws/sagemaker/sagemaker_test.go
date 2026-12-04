package sagemaker

import (
	"errors"
	"testing"
)

type prediction struct {
	Score float64 `json:"score"`
}

func TestDecodePrediction(t *testing.T) {
	value, err := decode[prediction]([]byte(`{"score":12.5}`), "application/json; charset=utf-8")
	if err != nil || value.Score != 12.5 {
		t.Fatalf("prediction = %+v, %v", value, err)
	}
	for _, body := range []string{`null`, `{"score":"12.5"}`, `{"score":12.5,"unexpected":true}`, `{"score":12.5} {}`} {
		if _, err := decode[prediction]([]byte(body), "application/json"); !errors.Is(err, ErrInvalidResponse) {
			t.Fatalf("accepted %q: %v", body, err)
		}
	}
	if _, err := decode[prediction]([]byte(`{"score":12.5}`), "text/csv"); !errors.Is(err, ErrInvalidResponse) {
		t.Fatal(err)
	}
}

func FuzzDecode(f *testing.F) {
	f.Add([]byte(`{"score":12.5}`))
	f.Add([]byte(`null`))
	f.Fuzz(func(t *testing.T, body []byte) {
		_, _ = decode[prediction](body, "application/json")
	})
}

func TestInvokeLimitsRejectBeforeRequest(t *testing.T) {
	for _, opts := range []InvokeOptions{{MaxRequestBytes: 1}, {MaxResponseBytes: -1}} {
		if _, err := InvokeJSONWithOptions[string, prediction](t.Context(), nil, "request", opts); err == nil {
			t.Fatal(opts)
		} else {
			var cfg *ConfigError
			if !errors.As(err, &cfg) {
				t.Fatal(err)
			}
		}
	}
}
