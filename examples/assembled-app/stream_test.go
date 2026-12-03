package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/kinesis"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/kinesis"
)

func provisionOrderStream(t *testing.T, ctx context.Context, session *core.Session, name string) {
	t.Helper()
	client := sdk.NewFromConfig(session.Raw())
	_, err := client.CreateStream(ctx, &sdk.CreateStreamInput{StreamName: aws.String(name), ShardCount: aws.Int32(2)})
	if err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := client.DeleteStream(ctx, &sdk.DeleteStreamInput{StreamName: aws.String(name)})
		return err
	})
	waiter := sdk.NewStreamExistsWaiter(client, func(options *sdk.StreamExistsWaiterOptions) {
		options.MinDelay, options.MaxDelay = 100*time.Millisecond, 500*time.Millisecond
	})
	if err := waiter.Wait(ctx, &sdk.DescribeStreamInput{StreamName: aws.String(name)}, 10*time.Second); err != nil {
		t.Fatal(err)
	}
}

func checkOrderStream(t *testing.T, ctx context.Context, httpClient *http.Client, addr string, client *kinesis.Client) {
	t.Helper()
	request := func(method, path, body, after string) *http.Response {
		req, err := http.NewRequestWithContext(ctx, method, "http://"+addr+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Host = "example.com"
		if after != "" {
			req.Header.Set("Kinesis-After", after)
		}
		res, err := httpClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	want := []orderInput{{SKU: "book", Quantity: 2}, {SKU: "book", Quantity: 5}}
	var sequence string
	for _, event := range want {
		body, err := json.Marshal(event)
		if err != nil {
			t.Fatal(err)
		}
		res := request(http.MethodPost, "/orders/stream/42/changes", string(body), sequence)
		sequence = res.Header.Get("Kinesis-Sequence")
		if err := res.Body.Close(); err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != http.StatusAccepted || sequence == "" {
			t.Fatalf("publish change: HTTP %d, sequence %q", res.StatusCode, sequence)
		}
	}
	var live orderInput
	for {
		res := request(http.MethodGet, "/orders/stream/42/projection", "", "")
		var err error
		if res.StatusCode == http.StatusOK {
			err = json.NewDecoder(res.Body).Decode(&live)
		}
		if err := errors.Join(err, res.Body.Close()); err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusNotFound {
			t.Fatalf("projection: HTTP %d", res.StatusCode)
		}
		if live == want[1] {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatalf("live projection: %+v", live)
		case <-time.After(100 * time.Millisecond):
		}
	}
	stopReplay := errors.New("replayed requested records")
	var replay []orderInput
	rebuilt := orderStream{projection: make(map[string]orderInput)}
	var shard string
	err := kinesis.Consume(ctx, client, nil, func(_ context.Context, record kinesis.Record[orderInput]) error {
		if len(replay) == 0 {
			shard = record.Position.Shard
		}
		if record.Key != "42" || shard == "" || record.Position.Shard != shard {
			t.Fatalf("unexpected replay record: %+v", record)
		}
		replay = append(replay, record.Value)
		rebuilt.apply(record)
		if len(replay) == len(want) {
			if record.Position.Sequence != sequence {
				t.Fatalf("last replay sequence = %q, expected %q", record.Position.Sequence, sequence)
			}
			return stopReplay
		}
		return nil
	})
	if !errors.Is(err, stopReplay) || !slices.Equal(replay, want) || rebuilt.projection["42"] != live {
		t.Fatalf("replay = %+v, live = %+v, error = %v", replay, live, err)
	}

	checkpoints := streamCheckpoints{}
	err = kinesis.Consume(ctx, client, checkpoints, func(_ context.Context, record kinesis.Record[orderInput]) error {
		if record.Value == want[1] {
			return stopReplay
		}
		return nil
	})
	if !errors.Is(err, stopReplay) || checkpoints[shard] == "" || checkpoints[shard] == sequence {
		t.Fatalf("checkpoint advanced beyond failed record: %v, error = %v", checkpoints, err)
	}
	err = kinesis.Consume(ctx, client, checkpoints, func(_ context.Context, record kinesis.Record[orderInput]) error {
		if record.Value != want[1] || record.Position.Sequence != sequence {
			t.Fatalf("resume returned %+v, expected %+v at %s", record, want[1], sequence)
		}
		return stopReplay
	})
	if !errors.Is(err, stopReplay) {
		t.Fatalf("resume = %v", err)
	}
}

type streamCheckpoints map[string]string

func (s streamCheckpoints) Load(_ context.Context, _, shard string) (string, error) {
	return s[shard], nil
}
func (s streamCheckpoints) Save(_ context.Context, _, shard, sequence string) error {
	s[shard] = sequence
	return nil
}
