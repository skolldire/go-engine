# Textract provider

`Open` reads the selected entry under `aws.textract.instances`. Its `bucket`
selects the S3 source. Use the returned client's `Bucket` when wiring an uploader
to the same bucket.
