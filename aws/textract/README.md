# AWS Textract

Analyze an invoice or receipt already stored in S3.

```go
reader, err := textract.New(session, textract.Config{Bucket: "my-invoices"})
invoices, err := reader.AnalyzeExpense(ctx, "invoices/reference.png")
```

Check both errors before using the result. Each `Invoice` includes the detected
supplier, date, total and line items. Missing detections are empty or omitted.
Dates, quantities and amounts retain the detected text, with a currency code
when Textract reports one. This preserves precision and avoids interpreting
locale-specific separators or ambiguous dates. If AWS reports multiple
candidates for a field, the result selects the highest-confidence detection.

Use the AWS region of the source bucket. The application identity needs
`textract:AnalyzeExpense` and access to the S3 object. The
[builder example](../../examples/assembled-app) archives the original upload in
S3 before extracting its fields. Its AWS Emulator test uses a PNG with an
explicit line-item table. In the tested emulator, the PDF probe returned the
summary fields and did not detect the table.

For unit tests, use [`textracttest.Analyzer`](textracttest/fake.go) and supply callbacks for the operations under test.
