# Migration

Keep your existing `func(context.Context, queue.Message[T]) error` unchanged
when moving from queue polling to Lambda. Replace the composition root with
`lambda.Start(lambdaevents.SQS(handler, options))` and enable partial batch
responses on the event source mapping.
