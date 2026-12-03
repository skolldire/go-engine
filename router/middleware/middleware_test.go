package middleware

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestRequestID(t *testing.T) {
	for _, accept := range []bool{false, true} {
		mw, e := RequestID(RequestIDConfig{AcceptIncoming: accept, Generate: func() string { return "generated" }})
		if e != nil {
			t.Fatal(e)
		}
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("X-Request-ID", "incoming")
		w := httptest.NewRecorder()
		mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id, ok := RequestIDFrom(r.Context())
			want := "generated"
			if accept {
				want = "incoming"
			}
			if !ok || id != want || w.Header().Get("X-Request-ID") != want {
				t.Fatal(id)
			}
		})).ServeHTTP(w, r)
	}
	mw, _ := RequestID(RequestIDConfig{})
	mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, _ := RequestIDFrom(r.Context())
		if len(id) != 32 {
			t.Fatal(id)
		}
	})).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	if _, e := RequestID(RequestIDConfig{Header: "bad\nheader"}); e == nil {
		t.Fatal("invalid header")
	}
}
func TestRecover(t *testing.T) {
	if _, e := Recover(nil); e == nil {
		t.Fatal("nil callback accepted")
	}
	for _, abort := range []bool{false, true} {
		func() {
			called := false
			w := httptest.NewRecorder()
			mw, e := Recover(func(w http.ResponseWriter, r *http.Request, v any) { called = true; w.WriteHeader(500) })
			if e != nil {
				t.Fatal(e)
			}
			defer func() {
				v := recover()
				if abort && v != http.ErrAbortHandler {
					t.Fatal("abort not propagated")
				}
				if !abort && v != nil {
					t.Fatal(v)
				}
				if called == abort || w.Body.Len() != 0 {
					t.Fatal(called, w.Body.String())
				}
			}()
			mw(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				if abort {
					panic(http.ErrAbortHandler)
				}
				panic("secret")
			})).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
		}()
	}
}

type testValueKey struct{}

func TestTimeout(t *testing.T) {
	for _, d := range []time.Duration{0, -1} {
		if _, e := Timeout(d); e == nil {
			t.Fatal("invalid timeout accepted")
		}
	}
	synctest.Test(t, func(t *testing.T) {
		ctx := context.WithValue(context.Background(), testValueKey{}, "value")
		r := httptest.NewRequest("GET", "/", nil).WithContext(ctx)
		mw, e := Timeout(time.Second)
		if e != nil {
			t.Fatal(e)
		}
		w := httptest.NewRecorder()
		mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, ok := r.Context().Deadline(); !ok {
				t.Fatal("missing deadline")
			}
			if r.Context().Value(testValueKey{}) != "value" {
				t.Fatal("lost context")
			}
			<-r.Context().Done()
			w.WriteHeader(201)
		})).ServeHTTP(w, r)
		if w.Code != 201 {
			t.Fatal("middleware replaced response")
		}
	})
}

func TestLimitBody(t *testing.T) {
	limit, err := LimitBody(3)
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range []struct {
		length int64
		data   string
		status int
		called bool
	}{{4, "abcd", 413, false}, {-1, "abcd", 413, true}, {3, "abc", 204, true}} {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body.data))
		req.ContentLength = body.length
		rec := httptest.NewRecorder()
		called := false
		limit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			called = true
			_, err := io.ReadAll(r.Body)
			var overflow *http.MaxBytesError
			if errors.As(err, &overflow) {
				w.WriteHeader(413)
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			w.WriteHeader(204)
		})).ServeHTTP(rec, req)
		if rec.Code != body.status || called != body.called {
			t.Fatalf("length %d: HTTP %d, handler reached=%v", body.length, rec.Code, called)
		}
	}
}
