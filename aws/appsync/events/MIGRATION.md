# Migration

| Previous integration | Replacement |
| --- | --- |
| Custom signed HTTP request to an AppSync Event API | Call `Client.Publish(ctx, channel, event)` and check the returned error. |
