// Package textracttest provides configurable doubles for textract tests.
package textracttest

import (
	"context"

	"github.com/skolldire/go-engine/aws/textract"
)

// Analyzer delegates operations to the callbacks configured by the test.
type Analyzer struct {
	AnalyzeExpenseFunc func(ctx context.Context, key string) ([]textract.Invoice, error)
	BucketName         string
}

// AnalyzeExpense calls the configured function.
func (f Analyzer) AnalyzeExpense(ctx context.Context, key string) ([]textract.Invoice, error) {
	return f.AnalyzeExpenseFunc(ctx, key)
}

// Bucket returns the configured value.
func (f Analyzer) Bucket() string {
	return f.BucketName
}
