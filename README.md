# o-agentkit

Standard-library-only agent runtime & reliability primitives for the o-family:

- `runlayer` — Streamable HTTP JSON-RPC 2.0 MCP proxy client with data-driven tool discovery
- `recover` — retry budget, silence timer, and structured failure classifier
- `bisect` — O(log N) candidate-set bisector with O(1) flake fast-path

See [API.md](API.md) for the stripped-down agent-readable API reference.
