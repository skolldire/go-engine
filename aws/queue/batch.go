package queue

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/aws/smithy-go"
	"github.com/skolldire/go-engine/aws/core"
)

// Outgoing describes a batch entry. Group and Deduplication apply to FIFO queues.
type Outgoing struct {
	Body          []byte
	Attributes    map[string]string
	Group         string
	Deduplication string
}

// BatchResult describes the outcome of one input entry.
type BatchResult struct {
	ID  string
	Err error
}

// SendBatch validates all entries, then sends chunks of up to ten.
func (c *Client) SendBatch(ctx context.Context, messages []Outgoing) ([]BatchResult, error) {
	if ctx == nil || len(messages) == 0 {
		return nil, &ConfigError{"Batch", "context and at least one entry are required"}
	}
	entries := make([]types.SendMessageBatchRequestEntry, len(messages))
	entryBytes := make([]int, len(messages))
	fifo := strings.HasSuffix(c.cfg.Name, ".fifo")
	for i, msg := range messages {
		if fifo != (msg.Group != "") || !fifo && msg.Deduplication != "" || len(msg.Group) > 128 || len(msg.Deduplication) > 128 {
			return nil, &ConfigError{"MessageGroup", "FIFO requires a group and standard queues omit FIFO settings"}
		}
		if c.deps.InjectHeaders != nil {
			msg.Attributes = c.deps.InjectHeaders(ctx, msg.Attributes)
		}
		attrs, size, err := c.messageAttributes(msg.Body, msg.Attributes)
		if err != nil {
			return nil, err
		}
		entryBytes[i] = size
		in := types.SendMessageBatchRequestEntry{Id: aws.String(strconv.Itoa(i)), MessageBody: aws.String(string(msg.Body)), MessageAttributes: attrs}
		if msg.Group != "" {
			in.MessageGroupId = aws.String(msg.Group)
		}
		if msg.Deduplication != "" {
			in.MessageDeduplicationId = aws.String(msg.Deduplication)
		}
		entries[i] = in
	}
	url, err := c.queueURL(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]BatchResult, len(messages))
	var failures error
	for start := 0; start < len(entries); {
		end, size := start, 0
		for end < len(entries) && end-start < 10 && entryBytes[end] <= c.cfg.MaxMessageBytes-size {
			size += entryBytes[end]
			end++
		}
		err := c.call(ctx, "send message batch", func(ctx context.Context) error {
			out, err := c.sdk.SendMessageBatch(ctx, &sqs.SendMessageBatchInput{QueueUrl: aws.String(url), Entries: entries[start:end]})
			if err != nil {
				return err
			}
			for _, ok := range out.Successful {
				i, parseErr := strconv.Atoi(aws.ToString(ok.Id))
				if parseErr == nil && i >= start && i < end {
					result[i].ID = aws.ToString(ok.MessageId)
				}
			}
			for _, bad := range out.Failed {
				i, parseErr := strconv.Atoi(aws.ToString(bad.Id))
				if parseErr == nil && i >= start && i < end {
					result[i].Err = core.OperationError("send batch entry", c.cfg.Name, c.region, &smithy.GenericAPIError{Code: aws.ToString(bad.Code)})
				}
			}
			return nil
		})
		if err != nil {
			c.forget(url, err)
			for i := start; i < len(result); i++ {
				result[i].Err = err
			}
			return result, errors.Join(failures, err)
		}
		for i := start; i < end; i++ {
			if result[i].ID == "" && result[i].Err == nil {
				result[i].Err = errors.New("SQS response omitted a batch entry")
			}
			failures = errors.Join(failures, result[i].Err)
		}
		start = end
	}
	return result, failures
}
