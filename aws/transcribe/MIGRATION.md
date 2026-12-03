# Migration

| Previous integration | Replacement |
| --- | --- |
| SDK `StartTranscriptionJob` | Call `Start` with the job ID, input key, and format. |
| SDK `GetTranscriptionJob` | Call `Status` with the job ID. |
| Decoding the S3 result manually | Call `DecodeTranscript` on the generated JSON. |
