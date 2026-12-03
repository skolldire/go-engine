# Migration

| Previous identifier | Replacement |
| --- | --- |
| Application-managed Comprehend calls (no legacy go-engine adapter) | Configure the language with `comprehend.New` and call `DetectSentiment`. |
