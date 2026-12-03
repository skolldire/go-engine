# Migration

| Legacy identifier | Replacement |
|---|---|
| `aws/preset.Options` | Call the new preset explicitly with typed settings, retain the resulting values, and track the closers in the application. |
| `aws/preset.Providers` | Call the new preset explicitly with typed settings, retain the resulting values, and track the closers in the application. |
| `cap:yaml.aws` | Move the shared environment, region and endpoint settings to aws.session. The credential provider uses AWS standard sources. |
| `aws/provider/awsbase.Client` | Load a shared explicit session and pass it to stateless named providers. Resources and shutdown belong to the caller. |
| `aws/provider/awsbase.ConfigKey` | Load a shared explicit session and pass it to stateless named providers. Resources and shutdown belong to the caller. |
| `aws/provider/awsbase.NewProvider` | Load a shared explicit session and pass it to stateless named providers. Resources and shutdown belong to the caller. |
| `aws/provider/awsbase.Provider` | Load a shared explicit session and pass it to stateless named providers. Resources and shutdown belong to the caller. |
| `aws/provider/awsbase.Provider.Close` | Load a shared explicit session and pass it to stateless named providers. Resources and shutdown belong to the caller. |
| `aws/provider/awsbase.Provider.ConfigKey` | Load a shared explicit session and pass it to stateless named providers. Resources and shutdown belong to the caller. |
| `aws/provider/awsbase.Provider.Init` | Load a shared explicit session and pass it to stateless named providers. Resources and shutdown belong to the caller. |
| `aws/provider/awsbase.Provider.Name` | Load a shared explicit session and pass it to stateless named providers. Resources and shutdown belong to the caller. |
| `aws/provider/awsbase.Settings` | Load a shared explicit session and pass it to stateless named providers. Resources and shutdown belong to the caller. |
| `cap:yaml.aws-service-clients` | Convert to aws.storage, aws.queue, aws.pubsub, aws.mail, aws.secrets and aws.table named instances. Review adapter fields before opening each instance. |
