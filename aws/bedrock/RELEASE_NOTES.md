# v0.3.0

StartAsync, GetAsync and WaitAsync use native asynchronous invocation. ConverseJSONWithSchema opts into native JSON Schema output. Existing tool-choice calls are unchanged.

StreamText suppresses serial middleware replays after the first visible callback. Outer retry policies must independently track visibility. No SDK retry settings changed.

# v0.2.0

Expose model configuration and request time budgets to the Bedrock LLM adapter.

# v0.1.0

- Decode Converse tool arguments as validated Go values.
- Select models and inference profiles through client configuration.

- Generate normalized Titan Text Embeddings V2 vectors with Embed.

Adds text conversation and streaming APIs and exposes Titan embedding token usage.
