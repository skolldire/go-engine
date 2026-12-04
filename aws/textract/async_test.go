package textract

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path"
	"testing"
	"time"

	"github.com/aws/smithy-go/encoding/cbor"
	"github.com/skolldire/go-engine/aws/core"
)

func TestExpenseAnalysisProtocol(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "fixture")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "fixture")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/cbor")
		w.Header().Set("Smithy-Protocol", "rpc-v2-cbor")
		data, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
			return
		}
		value, err := cbor.Decode(data)
		if err != nil {
			t.Error(err)
			return
		}
		body, ok := value.(cbor.Map)
		if !ok {
			t.Error("invalid request map")
			return
		}
		reply := cbor.Map{}
		switch path.Base(r.URL.Path) {
		case "StartExpenseAnalysis":
			location, _ := body["DocumentLocation"].(cbor.Map)
			object, _ := location["S3Object"].(cbor.Map)
			if body["ClientRequestToken"] != cbor.String("receipt-42") || object["Version"] != cbor.String("first") {
				t.Error(body)
			}
			reply["JobId"] = cbor.String("job-42")
		case "GetExpenseAnalysis":
			if body["JobId"] == cbor.String("pending") {
				reply["JobStatus"] = cbor.String("IN_PROGRESS")
				break
			}
			if body["JobId"] != cbor.String("job-42") {
				t.Error(body)
			}
			reply["JobStatus"] = cbor.String("SUCCEEDED")
			if body["NextToken"] == nil {
				reply["DocumentMetadata"] = cbor.Map{"Pages": cbor.Uint(2)}
				reply["ExpenseDocuments"] = cbor.List{cbor.Map{"ExpenseIndex": cbor.Uint(1), "SummaryFields": cbor.List{
					cbor.Map{"Type": cbor.Map{"Text": cbor.String("SUBTOTAL")}, "PageNumber": cbor.Uint(1), "ValueDetection": cbor.Map{"Text": cbor.String("0.00"), "Confidence": cbor.Float32(99)}},
				}}}
				reply["NextToken"] = cbor.String("page-2")
				break
			}
			if body["NextToken"] != cbor.String("page-2") {
				t.Error(body)
			}
			reply["ExpenseDocuments"] = cbor.List{cbor.Map{"ExpenseIndex": cbor.Uint(2)}}
		default:
			t.Error(r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = w.Write(cbor.Encode(reply))
	}))
	defer srv.Close()
	session, err := core.Load(t.Context(), core.Config{Region: "us-east-1", Endpoint: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	client, err := New(session, Config{Bucket: "receipts"})
	if err != nil {
		t.Fatal(err)
	}
	id, err := client.StartExpenseAnalysis(t.Context(), ExpenseSource{Key: "receipt.pdf", VersionID: "first", ClientToken: "receipt-42"})
	if err != nil || id != "job-42" {
		t.Fatal(id, err)
	}
	page, err := client.WaitExpenseAnalysis(t.Context(), id, DefaultPollOptions())
	if err != nil || page.Status != Succeeded || page.DocumentPages != 2 || len(page.Invoices) != 1 || page.Invoices[0].Subtotal == nil || page.Invoices[0].Subtotal.Text != "0.00" || page.Invoices[0].Total != nil || page.Next == "" {
		t.Fatal(page, err)
	}
	next, err := client.GetExpenseAnalysis(t.Context(), id, page.Next, 1)
	if err != nil || len(next.Invoices) != 1 || next.Invoices[0].Index != 2 || next.Next != "" {
		t.Fatal(next, err)
	}
	_, err = client.WaitExpenseAnalysis(t.Context(), "pending", PollOptions{Interval: time.Second, Timeout: 25 * time.Millisecond})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}
