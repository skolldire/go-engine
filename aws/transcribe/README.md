# Amazon Transcribe

Start a batch transcription from an existing S3 object and inspect its state.

```go
client, err := transcribe.New(session, transcribe.Config{InputBucket: input, OutputBucket: output}, transcribe.Dependencies{})
if err != nil { return err }
job, err := client.Start(ctx, transcribe.StartRequest{ID: "voice-1", InputKey: "audio/voice.wav", Format: transcribe.WAV})
```

Call `Status(ctx, job.ID)` to read the typed state. A completed job started
with this configuration has its JSON at `transcripts/<id>.json` in
`OutputBucket()`. Read it using your S3 client and pass the bytes to
`DecodeTranscript` to obtain the job ID and text. The decoder accepts an
explicit empty transcript and rejects a missing transcript field.

Provision both buckets and configure permissions before use. The default
language is `en-US`. The application controls storage and when to poll.

The client uses AWS JSON 1.1 with Amazon Transcribe and AWS Emulator. The SDK
handles request encoding and response decoding. Callers use typed jobs and
transcripts through the same API in both environments.

For unit tests, use [`transcribetest.Transcriber`](transcribetest/fake.go) and supply callbacks for the operations under test.

Use `Wait` for bounded local polling and `Result` with an injected reader
for the configured output bucket. The decoder verifies the expected job ID.
Waiting cancellation leaves the remote job running.
