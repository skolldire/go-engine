# Kinesis provider

`Open` reads the named entry under `aws.kinesis.instances`, applies the adapter
defaults and constructs a client. The `name` field identifies the deployed stream.
The application owns consumption and supplies any persistent checkpoints.
