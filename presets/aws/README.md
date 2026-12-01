# presets/aws

Call Load with the application's configuration snapshot to get a shared AWS
session from aws.session. Pass it to the AWS providers needed by the service.
Credentials use the normal AWS SDK chain.

Use Middleware to apply an existing client middleware chain to a service.
RetryReads with DefaultRetryConfig enables bounded backoff for read-only
calls. Write and delivery operations keep a single attempt unless the
application supplies an explicit policy.
