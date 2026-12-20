package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aws/smithy-go/eventstream"
	native "github.com/skolldire/go-engine/aws/bedrock"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/config/viper"
	"github.com/skolldire/go-engine/engine"
	provider "github.com/skolldire/go-engine/engine/providers/aws/bedrock"
	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/bedrock"
)

// The application retains a generation for the whole operation or tool
// conversation. All generations borrow the same process-owned session.
type invoiceModels struct {
	files    fs.FS
	session  *core.Session
	reloadMu sync.Mutex
	active   atomic.Pointer[bedrock.Client]
}

func invoiceProvider(client *native.Client, catalog []bedrock.Evidence) (*bedrock.Client, error) {
	return bedrock.NewValidated(client, bedrock.Requirements{bedrock.Structured: {}, bedrock.Stream: {}}, catalog, time.Now)
}

func (m *invoiceModels) reload(ctx context.Context) error {
	m.reloadMu.Lock()
	defer m.reloadMu.Unlock()
	cfg := viper.DefaultConfig()
	cfg.Files = []string{"app.yaml"}
	source, err := viper.New(cfg, viper.Dependencies{FS: m.files})
	if err != nil {
		return err
	}
	snapshot, err := engine.Load(ctx, engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{source}})
	if err != nil {
		return err
	}
	client, err := provider.Open(ctx, snapshot, m.session, provider.Config{Instance: "invoices"})
	if err != nil {
		return err
	}
	data, err := fs.ReadFile(m.files, "catalog.json")
	if err != nil {
		return err
	}
	var catalog []bedrock.Evidence
	if err = json.Unmarshal(data, &catalog); err != nil {
		return err
	}
	next, err := invoiceProvider(client, catalog)
	if err != nil {
		return fmt.Errorf("aws.bedrock.instances.invoices: %w", err)
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	m.active.Store(next)
	return nil
}

type invoiceLabel struct {
	Category string `json:"category"`
}

func classifyInvoice(ctx context.Context, p llm.StructuredProvider) (llm.StructuredResult[invoiceLabel], error) {
	return llm.ConverseJSONWithUsage(ctx, p, llm.Request[invoiceLabel]{
		Input: llm.Input{Prompt: "Classify invoice", Schema: []byte(`{"type":"object","properties":{"category":{"type":"string"}},"required":["category"],"additionalProperties":false}`)},
		Validate: func(v invoiceLabel) error {
			if v.Category != "billing" {
				return llm.ErrInvalidResponse
			}
			return nil
		},
	}, llm.GenerationOptions{})
}

func TestInvoiceReload(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "testing")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "testing")
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Path == "/model/A/converse-stream" {
			w.Header().Set("Content-Type", "application/vnd.amazon.eventstream")
			for _, event := range [][2]string{{"messageStart", `{"role":"assistant"}`}, {"contentBlockDelta", `{"contentBlockIndex":0,"delta":{"text":"A"}}`}, {"contentBlockStop", `{"contentBlockIndex":0}`}, {"messageStop", `{"stopReason":"end_turn"}`}} {
				var h eventstream.Headers
				h.Set(":message-type", eventstream.StringValue("event"))
				h.Set(":event-type", eventstream.StringValue(event[0]))
				h.Set(":content-type", eventstream.StringValue("application/json"))
				if err := eventstream.NewEncoder().Encode(w, eventstream.Message{Headers: h, Payload: []byte(event[1])}); err != nil {
					t.Error(err)
					return
				}
			}
			return
		}
		var req struct {
			ToolConfig, OutputConfig json.RawMessage
			InferenceConfig          struct{ MaxTokens int }
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil || req.InferenceConfig.MaxTokens != 1024 {
			t.Error("unexpected request")
		}
		switch r.URL.Path {
		case "/model/A/converse":
			if req.ToolConfig == nil || req.OutputConfig != nil {
				t.Error("expected forced tool")
			}
			_, _ = io.WriteString(w, `{"output":{"message":{"role":"assistant","content":[{"toolUse":{"name":"return_result","toolUseId":"id","input":{"category":"billing"}}}]}},"stopReason":"tool_use"}`)
		case "/model/B/converse":
			if req.OutputConfig == nil || req.ToolConfig != nil {
				t.Error("expected native schema")
			}
			_, _ = io.WriteString(w, `{"output":{"message":{"role":"assistant","content":[{"text":"{\"category\":\"billing\"}"}]}},"stopReason":"end_turn"}`)
		default:
			t.Error("unapproved route", r.URL.Path)
		}
	}))
	defer server.Close()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	m := invoiceModels{session: session, files: os.DirFS(root)}
	write := func(name string, data []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	data := invoiceCatalog(t)
	var catalog []bedrock.Evidence
	if err := json.Unmarshal(data, &catalog); err != nil {
		t.Fatal(err)
	}
	write("catalog.json", data)
	set := func(id string) {
		write("app.yaml", []byte("aws:\n  bedrock:\n    instances:\n      invoices:\n        model_id: "+id+"\n        max_tokens: 1024\n"))
	}
	check := func(c llm.StructuredProvider, id string) {
		t.Helper()
		result, err := classifyInvoice(ctx, c)
		if err != nil || result.Model != id || result.Value.Category != "billing" {
			t.Fatal(id, err)
		}
	}
	for _, id := range []string{"B", "A"} {
		direct, err := native.New(session, native.Config{ModelID: id, MaxTokens: 1024})
		if err != nil {
			t.Fatal(err)
		}
		p, err := invoiceProvider(direct, catalog)
		if err != nil {
			t.Fatal(err)
		}
		check(p, id)
		set(id)
		if err = m.reload(ctx); err != nil {
			t.Fatal(err)
		}
		check(m.active.Load(), id)
	}
	pinned := m.active.Load()
	started, resume := make(chan struct{}), make(chan struct{})
	done := make(chan error, 1)
	go func() {
		result, err := pinned.Stream(ctx, llm.ChatRequest{Messages: []llm.Message{{Role: llm.RoleUser, Text: "test"}}}, func(s string) error {
			if s != "A" {
				return errors.New("stream changed")
			}
			close(started)
			select {
			case <-resume:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})
		if result.Model != "A" && err == nil {
			err = errors.New("unexpected generation")
		}
		done <- err
	}()
	select {
	case <-started:
	case err := <-done:
		t.Fatal("stream exited", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	set("B")
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			if err := m.reload(ctx); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	check(m.active.Load(), "B")
	set("C")
	if err = m.reload(ctx); !errors.Is(err, bedrock.ErrUnknownCapability) || !strings.Contains(err.Error(), "invoices") {
		t.Fatal(err)
	}
	check(m.active.Load(), "B")
	check(pinned, "A")
	close(resume)
	if err = <-done; err != nil {
		t.Fatal(err)
	}
	set("A")
	if err = m.reload(ctx); err != nil {
		t.Fatal(err)
	}
	check(m.active.Load(), "A")
	if requests.Load() != 9 {
		t.Fatal(requests.Load())
	}
}

func invoiceCatalog(t testing.TB) []byte {
	t.Helper()
	var catalog []bedrock.Evidence
	yes := true
	for id, strategy := range map[string]string{"A": "forced-tool", "B": "native-json"} {
		for op, protocol := range map[bedrock.Operation]string{bedrock.Stream: "ConverseStream", bedrock.Structured: "Converse"} {
			catalog = append(catalog, bedrock.Evidence{ModelID: id, Region: "us-east-1", Operation: op, Protocol: protocol, Supported: &yes, Source: "fixture", Version: "1", Observed: time.Now().UTC().Add(-time.Minute), Expires: time.Now().UTC().Add(time.Hour), Features: []string{strategy}, MaxTokens: 1024})
		}
	}
	data, err := json.Marshal(catalog)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func BenchmarkInvoiceReload(b *testing.B) {
	b.Setenv("AWS_ACCESS_KEY_ID", "fixture")
	b.Setenv("AWS_SECRET_ACCESS_KEY", "fixture")
	session, err := core.Load(b.Context(), core.Config{Region: "us-east-1", Endpoint: "http://127.0.0.1:1"})
	if err != nil {
		b.Fatal(err)
	}
	root := b.TempDir()
	for name, data := range map[string][]byte{"catalog.json": invoiceCatalog(b), "app.yaml": []byte("aws: {bedrock: {instances: {invoices: {model_id: A, max_tokens: 1024}}}}")} {
		if err := os.WriteFile(filepath.Join(root, name), data, 0600); err != nil {
			b.Fatal(err)
		}
	}
	m := invoiceModels{session: session, files: os.DirFS(root)}
	for b.Loop() {
		if err := m.reload(b.Context()); err != nil {
			b.Fatal(err)
		}
	}
}
