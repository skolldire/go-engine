# Migration

| Previous identifier | Replacement |
| --- | --- |
| Application-managed Textract calls (no legacy go-engine adapter) | Use `textract.New` with the source bucket and call `AnalyzeExpense` with an object key. |
