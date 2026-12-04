package knowledgebase

import (
	"fmt"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentruntime/document"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentruntime/types"
)

func TestRetrievalFiltersAndSource(t *testing.T) {
	cfg, err := retrieval(Query{Text: "policy", Limit: 5, Equals: map[string]string{"tenant": "a", "type": "policy"}})
	if err != nil {
		t.Fatal(err)
	}
	filter, ok := cfg.VectorSearchConfiguration.Filter.(*types.RetrievalFilterMemberAndAll)
	if !ok || len(filter.Value) != 2 || aws.ToInt32(cfg.VectorSearchConfiguration.NumberOfResults) != 5 {
		t.Fatal(cfg)
	}
	item, err := decodeFragment(&types.RetrievalResultContent{Text: aws.String("source text")}, &types.RetrievalResultLocation{
		Type: types.RetrievalResultLocationTypeS3, S3Location: &types.RetrievalResultS3Location{Uri: aws.String("s3://docs/policy")},
	}, map[string]document.Interface{"tenant": document.NewLazyDocument("a")})
	if err != nil || item.Source.Reference != "s3://docs/policy" || string(item.Metadata["tenant"]) != `"a"` {
		t.Fatal(item, err)
	}
}

func FuzzQuery(f *testing.F) {
	f.Add("policy", 5, "tenant")
	f.Fuzz(func(t *testing.T, text string, limit int, key string) {
		_, _ = retrieval(Query{Text: text, Limit: limit, Equals: map[string]string{key: "a"}})
	})
}

func ExampleConfig() {
	fmt.Println((Config{ID: "ABCDEFGHIJ"}).Validate())
	// Output: <nil>
}
