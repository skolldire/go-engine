# AppConfig provider

`Open[T]` reads the selected entry from `aws.appconfig.instances`, applies the
adapter defaults and loads the first validated configuration. Pass the returned
client's `Run` method to the application lifecycle and read it with `Current`.
