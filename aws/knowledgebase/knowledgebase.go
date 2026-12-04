// Package knowledgebase retrieves evidence from Amazon Bedrock Knowledge Bases.
package knowledgebase

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/bedrockagentruntime"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentruntime/document"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentruntime/types"
	"github.com/skolldire/go-engine/aws/core"
)

var (
	// ErrInvalidResponse indicates an unexpected service result.
	ErrInvalidResponse = errors.New("knowledge base returned an invalid result")
	idPattern          = regexp.MustCompile(`^(?:[a-zA-Z0-9]{10}|arn:[a-z0-9-]+:bedrock:[a-z0-9-]+:[0-9]{12}:knowledge-base/[a-zA-Z0-9]{10})$`)
	modelPattern       = regexp.MustCompile(`^arn:[a-z0-9-]+:bedrock:[a-z0-9-]+:[0-9]*:[a-z0-9-]+/[a-zA-Z0-9_.:/-]+$`)
)

// Config selects a vector-backed knowledge base and an optional generation model ARN.
type Config struct {
	ID       string `mapstructure:"id"`
	ModelARN string `mapstructure:"model_arn"`
}

// DefaultConfig leaves resource selection explicit.
func DefaultConfig() Config { return Config{} }

// Validate checks identifiers before sending them to AWS.
func (c Config) Validate() error {
	if !idPattern.MatchString(c.ID) || c.ModelARN != "" && (len(c.ModelARN) > 2048 || !modelPattern.MatchString(c.ModelARN)) {
		return &core.ConfigError{Field: "knowledge_base", Reason: "requires a knowledge base ID and a valid model ARN when set"}
	}
	return nil
}

// Client accesses a preconfigured knowledge base.
type Client struct {
	session *core.Session
	native  *sdk.Client
	cfg     Config
}

// New configures a client without contacting AWS.
func New(s *core.Session, cfg Config) (*Client, error) {
	if s == nil {
		return nil, &core.ConfigError{Field: "session", Reason: "is required"}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Client{s, sdk.NewFromConfig(s.Raw()), cfg}, nil
}

// Raw returns the native client for advanced operations.
func (c *Client) Raw() *sdk.Client { return c.native }

// Query specifies a text query and exact string filters joined by AND.
type Query struct {
	Text   string
	Limit  int
	Equals map[string]string
}

// Source identifies the retrieval location and its type.
type Source struct{ Kind, Reference string }

// Fragment contains the retrieved text and source metadata.
type Fragment struct {
	Text, DocumentID string
	Source           Source
	Score            *float64
	Metadata         map[string]json.RawMessage
}

// Page contains retrieved fragments and a service continuation cursor.
type Page struct {
	Fragments []Fragment
	Next      string
}

// Citation links a response span to its retrieved references.
type Citation struct {
	Text       string
	Start, End *int32
	References []Fragment
}

// Generation holds the response text, cited fragments and optional session ID.
type Generation struct {
	Text, SessionID, GuardrailAction string
	Citations                        []Citation
}

func retrieval(q Query) (*types.KnowledgeBaseRetrievalConfiguration, error) {
	if len(q.Text) > 1000 || !utf8.ValidString(q.Text) || strings.TrimSpace(q.Text) == "" || q.Limit < 0 || q.Limit > 100 || len(q.Equals) > 5 {
		return nil, &core.ConfigError{Field: "query", Reason: "requires text up to 1000 bytes, a limit up to 100 and at most five filters"}
	}
	config := &types.KnowledgeBaseVectorSearchConfiguration{}
	if q.Limit != 0 {
		config.NumberOfResults = aws.Int32(int32(q.Limit))
	}
	keys := make([]string, 0, len(q.Equals))
	for key, value := range q.Equals {
		if key == "" || len(key) > 256 || len(value) > 2048 || !utf8.ValidString(key) || !utf8.ValidString(value) {
			return nil, &core.ConfigError{Field: "filter", Reason: "requires valid UTF-8 metadata names and values"}
		}
		keys = append(keys, key)
	}
	slices.Sort(keys)
	var filters []types.RetrievalFilter
	for _, key := range keys {
		filters = append(filters, &types.RetrievalFilterMemberEquals{Value: types.FilterAttribute{Key: aws.String(key), Value: document.NewLazyDocument(q.Equals[key])}})
	}
	switch len(filters) {
	case 0:
	case 1:
		config.Filter = filters[0]
	default:
		config.Filter = &types.RetrievalFilterMemberAndAll{Value: filters}
	}
	return &types.KnowledgeBaseRetrievalConfiguration{VectorSearchConfiguration: config}, nil
}

// Retrieve returns one page of results. Reuse the same query with the next cursor.
func (c *Client) Retrieve(ctx context.Context, q Query, cursor string) (Page, error) {
	config, err := retrieval(q)
	if err != nil {
		return Page{}, err
	}
	if len(cursor) > 2048 || strings.ContainsAny(cursor, " \t\r\n") {
		return Page{}, &core.ConfigError{Field: "cursor", Reason: "invalid continuation cursor"}
	}
	in := &sdk.RetrieveInput{KnowledgeBaseId: aws.String(c.cfg.ID), RetrievalQuery: &types.KnowledgeBaseQuery{Text: aws.String(q.Text)}, RetrievalConfiguration: config}
	if cursor != "" {
		in.NextToken = aws.String(cursor)
	}
	out, err := core.CallRead(ctx, c.session, nil, "retrieve knowledge", c.cfg.ID, func(ctx context.Context) (*sdk.RetrieveOutput, error) { return c.native.Retrieve(ctx, in) })
	if err != nil {
		return Page{}, err
	}
	result := Page{Next: aws.ToString(out.NextToken), Fragments: make([]Fragment, 0, len(out.RetrievalResults))}
	for _, r := range out.RetrievalResults {
		fragment, err := decodeFragment(r.Content, r.Location, r.Metadata)
		if err != nil || r.Score != nil && (math.IsNaN(*r.Score) || math.IsInf(*r.Score, 0)) {
			return Page{}, ErrInvalidResponse
		}
		fragment.DocumentID, fragment.Score = aws.ToString(r.DocumentId), r.Score
		result.Fragments = append(result.Fragments, fragment)
	}
	return result, nil
}

// RetrieveAndGenerate returns a cited answer from the configured generation model.
func (c *Client) RetrieveAndGenerate(ctx context.Context, q Query, session string) (Generation, error) {
	config, err := retrieval(q)
	if err != nil {
		return Generation{}, err
	}
	if c.cfg.ModelARN == "" || len(session) > 100 {
		return Generation{}, &core.ConfigError{Field: "generation", Reason: "requires a model ARN and a session ID up to 100 bytes"}
	}
	in := &sdk.RetrieveAndGenerateInput{Input: &types.RetrieveAndGenerateInput{Text: aws.String(q.Text)},
		RetrieveAndGenerateConfiguration: &types.RetrieveAndGenerateConfiguration{Type: types.RetrieveAndGenerateTypeKnowledgeBase,
			KnowledgeBaseConfiguration: &types.KnowledgeBaseRetrieveAndGenerateConfiguration{KnowledgeBaseId: aws.String(c.cfg.ID), ModelArn: aws.String(c.cfg.ModelARN), RetrievalConfiguration: config}}}
	if session != "" {
		in.SessionId = aws.String(session)
	}
	out, err := core.Call(ctx, c.session, nil, "retrieve and generate", c.cfg.ID, func(ctx context.Context) (*sdk.RetrieveAndGenerateOutput, error) {
		return c.native.RetrieveAndGenerate(ctx, in)
	})
	if err != nil {
		return Generation{}, err
	}
	if out.Output == nil {
		return Generation{}, ErrInvalidResponse
	}
	result := Generation{Text: aws.ToString(out.Output.Text), SessionID: aws.ToString(out.SessionId), GuardrailAction: string(out.GuardrailAction)}
	for _, r := range out.Citations {
		var cite Citation
		if r.GeneratedResponsePart != nil && r.GeneratedResponsePart.TextResponsePart != nil {
			part := r.GeneratedResponsePart.TextResponsePart
			cite.Text = aws.ToString(part.Text)
			if part.Span != nil {
				cite.Start, cite.End = part.Span.Start, part.Span.End
			}
		}
		for _, ref := range r.RetrievedReferences {
			fragment, err := decodeFragment(ref.Content, ref.Location, ref.Metadata)
			if err != nil {
				return Generation{}, err
			}
			cite.References = append(cite.References, fragment)
		}
		result.Citations = append(result.Citations, cite)
	}
	return result, nil
}

func decodeFragment(content *types.RetrievalResultContent, loc *types.RetrievalResultLocation, metadata map[string]document.Interface) (Fragment, error) {
	var out Fragment
	if content != nil {
		out.Text = aws.ToString(content.Text)
	}
	if loc != nil {
		out.Source.Kind = string(loc.Type)
		switch {
		case loc.S3Location != nil:
			out.Source.Reference = aws.ToString(loc.S3Location.Uri)
		case loc.WebLocation != nil:
			out.Source.Reference = aws.ToString(loc.WebLocation.Url)
		case loc.CustomDocumentLocation != nil:
			out.Source.Reference = aws.ToString(loc.CustomDocumentLocation.Id)
		case loc.KendraDocumentLocation != nil:
			out.Source.Reference = aws.ToString(loc.KendraDocumentLocation.Uri)
		case loc.ConfluenceLocation != nil:
			out.Source.Reference = aws.ToString(loc.ConfluenceLocation.Url)
		case loc.GoogleDriveLocation != nil:
			out.Source.Reference = aws.ToString(loc.GoogleDriveLocation.Url)
		case loc.OneDriveLocation != nil:
			out.Source.Reference = aws.ToString(loc.OneDriveLocation.Url)
		case loc.SalesforceLocation != nil:
			out.Source.Reference = aws.ToString(loc.SalesforceLocation.Url)
		case loc.SharePointLocation != nil:
			out.Source.Reference = aws.ToString(loc.SharePointLocation.Url)
		case loc.SqlLocation != nil:
			out.Source.Reference = aws.ToString(loc.SqlLocation.Query)
		}
	}
	if len(metadata) > 0 {
		out.Metadata = make(map[string]json.RawMessage, len(metadata))
		for key, entry := range metadata {
			if entry == nil {
				continue
			}
			raw, err := entry.MarshalSmithyDocument()
			if err != nil || !json.Valid(raw) {
				return Fragment{}, ErrInvalidResponse
			}
			out.Metadata[key] = raw
		}
	}
	return out, nil
}
