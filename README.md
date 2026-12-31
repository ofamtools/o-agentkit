# o-agentkit

Standard-library-only AI agent runtime, transcript, quota, and reliability primitives for the o-family:

- `runlayer` — Streamable HTTP JSON-RPC 2.0 MCP proxy client with data-driven tool discovery
- `recover` — retry budget, silence timer, and structured failure classifier
- `bisect` — O(log N) candidate-set bisector with O(1) flake fast-path
- `secrets` — secret pattern detection and redaction (API keys, tokens, private keys)
- `ghcli` — GitHub CLI (`gh`) binary locator and runner
- `github` — read-only GitHub GraphQL/REST pull request, review, CI check, and diff watcher source
- `checker` — inter-agent message secret and policy checker
- `harnesses` — embedded canonical CLI AI harness specifications (`claude`, `codex`, `antigravity`, `omp`)
- `transcript` — unified AI coding-agent transcript parser (exchanges and work steps)
- `providerusage` — local read-only quota/usage collectors for Google, Anthropic, and OpenAI CLIs
- `agenttasks` — helper prompt builder and reply parser for extracting work history from exchanges
- `stagger` — serialized, cancelable spacing gate for background helper starts

See [API.md](API.md) for the stripped-down agent-readable API reference.
