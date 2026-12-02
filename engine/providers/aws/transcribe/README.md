# Transcribe builder provider

```yaml
aws:
  transcribe:
    instances:
      support-voice:
        input_bucket: support-recordings
        output_bucket: support-transcripts
        language: en-US
```

```go
client, err := transcribe.Open(ctx, snapshot, session, transcribe.Config{Instance: "support-voice"}, adapter.Dependencies{})
```

The provider loads a named profile from the builder snapshot and validates
the bucket settings and language.
