# Migration

| Previous identifier | Replacement |
| --- | --- |
| Application-managed Bedrock Converse calls (no legacy go-engine adapter) | Use `bedrock.New` and `ConverseJSON` with a typed validator. |

## Unreleased

StartAsync, GetAsync and WaitAsync use native asynchronous invocation. ConverseJSONWithSchema opts into native JSON Schema output. Existing tool-choice calls are unchanged.

StreamText suppresses serial middleware replays after the first visible callback. Outer retry policies must independently track visibility. No SDK retry settings changed.
