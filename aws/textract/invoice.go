package textract

import (
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/textract/types"
)

// Invoice holds the normalized field names reported for one invoice or receipt.
// Date uses the text printed on the source document.
type Invoice struct {
	Index    int32          `json:"index"`
	Supplier string         `json:"supplier,omitempty"`
	Date     string         `json:"date,omitempty"`
	Total    *Amount        `json:"total,omitempty"`
	Items    []LineItem     `json:"items"`
	Subtotal *Amount        `json:"subtotal,omitempty"`
	Tax      *Amount        `json:"tax,omitempty"`
	TaxID    string         `json:"tax_id,omitempty"`
	Currency string         `json:"currency,omitempty"`
	Fields   []ExpenseField `json:"fields,omitempty"`
}

// ExpenseField retains source text and optional service metadata.
type ExpenseField struct {
	Type       string   `json:"type"`
	Text       string   `json:"text"`
	Label      string   `json:"label,omitempty"`
	Page       *int32   `json:"page,omitempty"`
	Confidence *float32 `json:"confidence,omitempty"`
	Currency   string   `json:"currency,omitempty"`
}

// Amount preserves exact recognized text and the currency code when detected.
type Amount struct {
	Text     string `json:"text"`
	Currency string `json:"currency,omitempty"`
}

// LineItem holds the normalized fields reported for one invoice row.
type LineItem struct {
	Description string  `json:"description,omitempty"`
	ProductCode string  `json:"product_code,omitempty"`
	Quantity    string  `json:"quantity,omitempty"`
	UnitPrice   *Amount `json:"unit_price,omitempty"`
	Price       *Amount `json:"price,omitempty"`
	Text        string  `json:"text,omitempty"`
}

type detected struct {
	amount     Amount
	confidence float32
}

func bestFields(source []types.ExpenseField) map[string]detected {
	fields := make(map[string]detected, len(source))
	for _, field := range source {
		if field.Type == nil || field.ValueDetection == nil {
			continue
		}
		kind := aws.ToString(field.Type.Text)
		text := strings.TrimSpace(aws.ToString(field.ValueDetection.Text))
		if kind == "" || text == "" {
			continue
		}
		confidence := aws.ToFloat32(field.ValueDetection.Confidence)
		if previous, ok := fields[kind]; ok && previous.confidence >= confidence {
			continue
		}
		amount := Amount{Text: text}
		if field.Currency != nil {
			amount.Currency = aws.ToString(field.Currency.Code)
		}
		fields[kind] = detected{amount: amount, confidence: confidence}
	}
	return fields
}

func (field detected) optionalAmount() *Amount {
	if field.amount.Text == "" {
		return nil
	}
	return &field.amount
}

func mapExpenses(documents []types.ExpenseDocument) []Invoice {
	invoices := make([]Invoice, 0, len(documents))
	for _, doc := range documents {
		summary := bestFields(doc.SummaryFields)
		invoice := Invoice{
			Index: aws.ToInt32(doc.ExpenseIndex), Supplier: summary["VENDOR_NAME"].amount.Text,
			Date: summary["INVOICE_RECEIPT_DATE"].amount.Text, Total: summary["TOTAL"].optionalAmount(),
			Items: make([]LineItem, 0), Subtotal: summary["SUBTOTAL"].optionalAmount(), Tax: summary["TAX"].optionalAmount(),
			TaxID: summary["VENDOR_VAT_NUMBER"].amount.Text, Currency: summary["TOTAL"].amount.Currency,
			Fields: expenseFields(doc.SummaryFields),
		}
		for _, group := range doc.LineItemGroups {
			for _, row := range group.LineItems {
				fields := bestFields(row.LineItemExpenseFields)
				invoice.Items = append(invoice.Items, LineItem{
					Description: fields["ITEM"].amount.Text, ProductCode: fields["PRODUCT_CODE"].amount.Text,
					Quantity: fields["QUANTITY"].amount.Text, UnitPrice: fields["UNIT_PRICE"].optionalAmount(),
					Price: fields["PRICE"].optionalAmount(), Text: fields["EXPENSE_ROW"].amount.Text,
				})
			}
		}
		invoices = append(invoices, invoice)
	}
	return invoices
}

// expenseFields keeps every reported summary field, including labels not normalized above.
func expenseFields(fields []types.ExpenseField) []ExpenseField {
	var out []ExpenseField
	for _, field := range fields {
		if field.Type == nil || field.ValueDetection == nil {
			continue
		}
		value := ExpenseField{Type: aws.ToString(field.Type.Text), Text: aws.ToString(field.ValueDetection.Text),
			Page: field.PageNumber, Confidence: field.ValueDetection.Confidence}
		if field.LabelDetection != nil {
			value.Label = aws.ToString(field.LabelDetection.Text)
		}
		if field.Currency != nil {
			value.Currency = aws.ToString(field.Currency.Code)
		}
		out = append(out, value)
	}
	return out
}
