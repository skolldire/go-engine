# Migration

The Secrets Manager adapter is new. Move plaintext configuration values into
Secrets Manager, use `${secret:NAME}` in the local file, and pass the client
as the configuration resolver. Existing Parameter Store bindings continue
to supply ordinary settings.
