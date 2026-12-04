# AWS Rekognition

Detect general labels in a PNG or JPEG already stored in S3.

```go
cfg := rekognition.DefaultConfig()
cfg.Bucket = "my-images"
client, err := rekognition.New(session, cfg)
labels, err := client.DetectLabels(ctx, "images/example.png")
```

Check each error before continuing. Each label carries its name and a
confidence percentage between 0 and 100. The default configuration requests
labels at or above 55 percent. Set `MinConfidence` to change the threshold.
An image can yield an empty list.

The AWS identity needs `rekognition:DetectLabels` and read access to the S3
object. Use the source bucket's AWS region. The
[builder example](../../examples/assembled-app) uploads and labels a PNG
in AWS Emulator. The test verifies a composition label, rather than evaluating
the accuracy of object detection in photographs.

For unit tests, use [`rekognitiontest.Detector`](rekognitiontest/fake.go) and supply callbacks for the operations under test.

`DetectModerationLabels` returns the moderation taxonomy for an S3 image,
with optional version pinning, scores and hierarchy. The application
chooses its own moderation thresholds and policy.
