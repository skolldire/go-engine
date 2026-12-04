# Migration

Keep your existing `func(context.Context, queue.Message[T]) error` unchanged
when moving from queue polling to Lambda. Replace the composition root with
`lambda.Start(lambdaevents.SQS(handler, options))` and enable partial batch
responses on the event source mapping.

The module's pre-release import path is now
`github.com/skolldire/go-engine/aws/lambdaevents`. Replace any local references
to the previous path in imports, workspace entries and Go module replacements.
