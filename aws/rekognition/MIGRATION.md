# Migration

| Previous identifier | Replacement |
| --- | --- |
| Application-managed Rekognition calls (no legacy go-engine adapter) | Use `rekognition.New` with a source bucket and call `DetectLabels` with an object key. |
