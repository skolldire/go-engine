package lambdatest

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
)

// HTTP exposes a raw Lambda handler as a local POST endpoint for JSON events.
func HTTP(invoke func(context.Context, json.RawMessage) (any, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 6<<20))
		if err != nil || !json.Valid(body) {
			http.Error(w, "invalid event body", http.StatusBadRequest)
			return
		}
		if invoke == nil {
			http.Error(w, "no Lambda handler", http.StatusInternalServerError)
			return
		}
		result, err := invoke(r.Context(), body)
		if err != nil {
			http.Error(w, "Lambda invocation failed", http.StatusInternalServerError)
			return
		}
		encoded, err := json.Marshal(result)
		if err != nil {
			http.Error(w, "invalid Lambda result", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(encoded)
	})
}
