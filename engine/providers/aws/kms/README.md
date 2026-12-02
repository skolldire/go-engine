# KMS provider

`Open` reads the selected entry under `aws.kms.instances` and opens a client
with its symmetric key alias. The caller supplies the encryption context.
