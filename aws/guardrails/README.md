# Bedrock Guardrails

Configure the guardrail identifier and pin its version. Call
`Evaluate(ctx, guardrails.Input, text)` or `Evaluate(ctx, guardrails.Output, text)`.
The adapter reports allowed, blocked or redacted text and actionable policy
categories. It omits sensitive substrings from findings. The application
decides how to handle a service failure and whether redacted text is acceptable.

This module uses Bedrock Runtime ApplyGuardrail. Grant `bedrock:ApplyGuardrail`
for the configured guardrail ARN. Policy mapping is qualified with service
fixtures. Model and policy efficacy require real AWS verification.
