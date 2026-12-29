# o-agentkit

Standard-library-only AI agent runtime, transcript, quota, and reliability primitives for the o-family:

- `runlayer` — Streamable HTTP JSON-RPC 2.0 MCP proxy client with data-driven tool discovery
- `recover` — retry budget, silence timer, and structured failure classifier
- `bisect` — O(log N) candidate-set bisector with O(1) flake fast-path
- `secrets` — secret pattern detection and redaction (API keys, tokens, private keys)
- `ghcli` — GitHub CLI (`gh`) binary locator and runner
- `checker` — inter-agent message secret and policy checker
- `harnesses` — embedded canonical CLI AI harness specifications (`claude`, `codex`, `antigravity`, `omp`)
- `transcript` — unified AI coding-agent transcript parser (exchanges and work steps)
- `providerusage` — local read-only quota/usage collectors for Google, Anthropic, and OpenAI CLIs

See [API.md](API.md) for the stripped-down agent-readable API reference.
