# presets/aws

Call Load with the application's configuration snapshot to get a shared AWS
session from aws.session. Pass it to the AWS providers needed by the service.
Credentials use the normal AWS SDK chain.

Use Middleware to apply an existing client middleware chain to a service.
RetryReads with DefaultRetryConfig enables bounded backoff for read-only
calls that their adapter declares with `core.CallRead`. Pass the decorator to
the adapter or install it on the shared session with `session.WithMiddleware`.
Adapter middleware takes precedence over session middleware. Writes, message
delivery, and AppConfig polling with a single-use token keep a single attempt.
