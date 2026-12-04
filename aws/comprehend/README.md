# AWS Comprehend

Detect the prevailing sentiment and four confidence scores for UTF-8 text.

```go
client, err := comprehend.New(session, comprehend.Config{Language: "en"})
result, err := client.DetectSentiment(ctx, "Thank you for the excellent support.")
```

Check each error before continuing. The result contains `POSITIVE`, `NEGATIVE`,
`NEUTRAL` or `MIXED` and the score for each of those categories on a 0 to 1 scale.
Choose a supported language matching the text. `DefaultConfig` selects English.
Input must be nonblank and at most 5 KiB.

The application's AWS identity needs `comprehend:DetectSentiment`. The
[builder example](../../examples/assembled-app) uses AWS Emulator to verify
the endpoint and the typed response for synthetic support messages.

For unit tests, use [`comprehendtest.Detector`](comprehendtest/fake.go) and supply callbacks for the operations under test.

`DetectPII` reports entity types, character offsets and confidence for
English or Spanish input. It does not return detected substrings or decide
whether to redact them.
