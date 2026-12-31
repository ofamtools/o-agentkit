<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner-dark.svg">
    <img alt="o-agentkit" src="assets/banner-light.svg" width="760">
  </picture>
  <br>
  <a href="https://github.com/ofamtools/o-agentkit/releases"><img alt="Latest release" src="https://img.shields.io/github/v/release/ofamtools/o-agentkit"></a>
  <a href="https://pkg.go.dev/ofam.dev/o-agentkit"><img alt="Go Reference" src="https://pkg.go.dev/badge/ofam.dev/o-agentkit.svg"></a>
  <a href="go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/ofamtools/o-agentkit"></a>
  <a href="https://ofam.dev/o-agentkit/"><img alt="ofam.dev" src="https://img.shields.io/badge/ofam.dev-o--agentkit-ffb43a?labelColor=2a1a12"></a>
</p>

<p align="center">
  <strong>o-agentkit</strong> is a standard-library-only Go toolkit for orchestrating CLI AI coding agents — canonical harness specs, incremental transcript readers, local quota collectors, secret &amp; policy checking, GitHub PR watchers, and reliability primitives.
</p>

Zero third-party runtime dependencies: every package runs purely on the Go standard library (with `o-archtest` for static encapsulation checks).

Module `ofam.dev/o-agentkit` · requires Go 1.26 or newer · [API Reference](API.md).

## Install

```sh
go get ofam.dev/o-agentkit@latest
```

## Package Map

`o-agentkit` ships **12** focused Go packages:

| Package | Responsibility |
| --- | --- |
| `ofam.dev/o-agentkit/harnesses` | Embedded canonical JSON specifications for CLI AI harnesses and shell (binaries, args, hooks, transcript globs, skill dirs, tool categories) |
| `ofam.dev/o-agentkit/transcript` | Read-only incremental parser for on-disk agent conversations (`Exchange` prompt/answer pairs and file-mutating `Step` records) |
| `ofam.dev/o-agentkit/providerusage` | Local read-only quota/usage collectors and sanitized integration health checks for Google, Anthropic, and OpenAI CLIs |
| `ofam.dev/o-agentkit/agenttasks` | Helper prompt builder and tolerant JSON reply parser for extracting structured work history from agent exchanges |
| `ofam.dev/o-agentkit/runlayer` | Streamable HTTP JSON-RPC 2.0 MCP proxy client with session-scoped tool discovery, argument templating, and `FieldMap` extraction |
| `ofam.dev/o-agentkit/secrets` | Known-format secret detection (`SecretIn`) and idempotent redaction (`HideSecrets`, `HideLikelySecrets`) for API keys, tokens, and private keys |
| `ofam.dev/o-agentkit/checker` | Inter-agent message secret and policy rule engine (`Look`) plus secondary model judge prompt/response helpers |
| `ofam.dev/o-agentkit/recover` | Automatic fresh-agent retry `Budget`, silence watchdog timer, and structured failure classifier (`infra`, `flake`, `clash`, `agent_silent`, `code`) |
| `ofam.dev/o-agentkit/bisect` | `O(log N)` candidate-set bisector with `O(1)` flake fast-path and pair-interaction narrowing |
| `ofam.dev/o-agentkit/stagger` | Serialized, context-cancelable spacing `Gate` for pacing background helper starts |
| `ofam.dev/o-agentkit/ghcli` | GitHub CLI (`gh`) binary locator, `hosts.yml` login reader, and command builder |
| `ofam.dev/o-agentkit/github` | Read-only GitHub GraphQL/REST `Source` for pull requests, reviews, CI checks, commits, and truncated file diffs |

## Architecture

```mermaid
flowchart LR
  H["harnesses"] --> T["transcript"]
  T --> AT["agenttasks"]
  H --> PU["providerusage"]
  SEC["secrets"] --> CHK["checker"]
  SEC --> AT
  REC["recover"] --> ORCH["Agent Orchestrator"]
  BIS["bisect"] --> ORCH
  STG["stagger"] --> ORCH
  RL["runlayer (MCP Proxy)"] --> ORCH
  GHC["ghcli"] --> GH["github (PR Watcher)"]
  GH --> ORCH
```

## Quick Start

```go
package main

import (
	"fmt"

	"ofam.dev/o-agentkit/bisect"
	"ofam.dev/o-agentkit/harnesses"
	"ofam.dev/o-agentkit/recover"
	"ofam.dev/o-agentkit/secrets"
)

func main() {
	// 1. Inspect embedded canonical CLI harness definitions.
	for _, h := range harnesses.Runnable() {
		fmt.Printf("harness=%s binary=%s\n", h.ID, h.Binary)
	}

	// 2. Redact sensitive tokens before logging or display.
	safe := secrets.HideLikelySecrets("Authorization: Bearer example-placeholder-token")
	fmt.Println("sanitized:", safe)

	// 3. Classify failures and manage automatic retry budgets.
	class := recover.Classify("connection reset by peer", nil)
	budget := recover.NewBudget(2, recover.DefaultSilentAutoRetrySec)
	fmt.Printf("class=%s retry_limit=%d\n", class, budget.Limit())

	// 4. Pinpoint a breaking branch in O(log N) probes.
	branches := []string{"feat/a", "feat/b", "feat/c", "feat/d"}
	blamed, _, _, _, _ := bisect.Find("main", branches, "", func(_ string, with []int) (bisect.Outcome, error) {
		for _, idx := range with {
			if idx == 2 {
				return bisect.Failed, nil
			}
		}
		return bisect.Passed, nil
	})
	fmt.Println("blamed:", blamed)
}
```

## Design Principles & Testing

- **Standard-library-only runtime:** Zero third-party runtime dependencies — lightweight to import into any CLI, daemon, or CI pipeline.
- **Read-only by default & secret-safe:** Transcript readers, quota collectors, and GitHub watchers never mutate external state, and secret redaction runs before logs or helper prompts leave the process. Encapsulation is enforced by [`ofam.dev/o-archtest`](https://ofam.dev/o-archtest/).
- **Run the test suite:**

```sh
go test -race ./...
```

## In the o-family

Part of the [ofam.dev](https://ofam.dev/) stack powering [mabuchii](https://ofam.dev/mabuchii/) — alongside [`o-tui`](https://ofam.dev/o-tui/), [`o-term`](https://ofam.dev/o-term/), [`o-edit`](https://ofam.dev/o-edit/), [`o-hostkit`](https://ofam.dev/o-hostkit/), and [`o-archtest`](https://ofam.dev/o-archtest/).
