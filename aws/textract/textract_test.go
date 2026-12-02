package textract

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/textract/types"
)

func field(kind, text, currency string, confidence float32) types.ExpenseField {
	return types.ExpenseField{Type: &types.ExpenseType{Text: aws.String(kind)},
		ValueDetection: &types.ExpenseDetection{Text: aws.String(text), Confidence: aws.Float32(confidence)},
		Currency:       &types.ExpenseCurrency{Code: aws.String(currency)},
	}
}

func TestMapExpenses(t *testing.T) {
	got := mapExpenses([]types.ExpenseDocument{
		{ExpenseIndex: aws.Int32(1), SummaryFields: []types.ExpenseField{
			{}, field("VENDOR_NAME", "LOW", "", 40), field("VENDOR_NAME", "ACME", "", 99),
			field("INVOICE_RECEIPT_DATE", "15/10/2026", "", 99), field("TOTAL", "USD 1,230.50", "USD", 98),
		}, LineItemGroups: []types.LineItemGroup{{LineItems: []types.LineItemFields{{LineItemExpenseFields: []types.ExpenseField{
			field("ITEM", "Paper", "", 99), field("QUANTITY", "2", "", 99), field("PRICE", "25.00", "", 99),
		}}}}}},
		{},
	})
	if len(got) != 2 || got[0].Index != 1 || got[0].Supplier != "ACME" || got[0].Date != "15/10/2026" ||
		got[0].Total == nil || *got[0].Total != (Amount{Text: "USD 1,230.50", Currency: "USD"}) || got[1].Total != nil {
		t.Fatalf("unexpected expenses: %+v", got)
	}
	items := got[0].Items
	if len(items) != 1 || items[0].Description != "Paper" || items[0].Quantity != "2" || items[0].Price == nil || items[0].Price.Text != "25.00" {
		t.Fatalf("unexpected items: %+v", items)
	}
}

func FuzzMapExpenses(f *testing.F) {
	f.Add("TOTAL", "USD 12.50", "USD")
	f.Fuzz(func(t *testing.T, kind, text, currency string) {
		got := mapExpenses([]types.ExpenseDocument{{SummaryFields: []types.ExpenseField{field(kind, text, currency, 99)}}})
		if len(got) != 1 {
			t.Fatal("document was discarded")
		}
	})
}
