# Jev / System One integration review

Review date: 2026-11-03. Protocol basis: the official TypeSafe `https://api.typesafe.ai/openapi.json` (OpenAPI 3.1.0, API schema 0.2.0).

## Requests and configuration

- Bearer API key authentication; `POST /v1/systemone` submits `model`, `state` and named `questions`. Interception verdicts use a `choice` question with `allow / ask / deny` criteria.
- `GET /v1/models` returns `models[].name`, not the OpenAI-style `data[].id`. The model management page can load the models available to the account; the default alias is `jev-latest`.
- The base URL accepts the service root, `/v1`, or the full `/v1/systemone` address. Only HTTP(S) is accepted; query parameters and fragments are rejected.
- It uses the dedicated proxy from the configuration. An empty proxy means a direct connection and does not inherit the process proxy environment. A Jev configuration can only be used as an interception judge, never as a chat or task model.

## Verdicts and failure handling

- The type of `answers.decision`, the verdict value, the mandatory confidence and the three probability fields are all validated. Confidence and probabilities must be finite numbers in 0 to 1; an invalid response goes through the existing retry and failure policy and is never treated as a valid allow.
- A result below the configured threshold is escalated to manual approval. When the evidence is incomplete or truncated, a Jev `allow` becomes an `ask`.
- HTTP errors, malformed responses and cancellations or timeouts count as call failures; production calls honour the single-attempt timeout and retry configuration of the judge. Connection tests and model list queries are capped at 30 seconds.
- Accounting uses the official `usage.input_tokens` and `usage.output_tokens`. The review record keeps the input and a summary of the configuration.

## Verification scope

Automated tests cover the native model list protocol, the proxy, URL normalisation, normal verdicts, malformed responses, low confidence, evidence truncation, usage and the management API wiring. Frontend type checking, the static export and the existing frontend API regression tests are part of the release verification too.

**No real Jev API key was used** during verification; the endpoints were exercised against recorded and synthetic responses.
