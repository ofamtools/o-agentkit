# o-agentkit — Agent Instructions

Module: `ofam.dev/o-agentkit` (Go 1.26+)

## 1. What This Package Owns (vs `mabuchii` & Sibling `o-*` Libraries)

`o-agentkit` owns standard-library-only primitives for orchestrating CLI AI coding agents across its 12 packages:
- **Harnesses & conversations:** `harnesses`, `transcript`, `providerusage`, `agenttasks`
- **MCP & policy/security:** `runlayer`, `secrets`, `checker`
- **Orchestration reliability:** `recover`, `bisect`, `stagger`
- **GitHub integration:** `ghcli`, `github`

**Dependency & ownership boundaries:**
- **Zero third-party runtime dependencies:** runtime packages use ONLY the Go standard library (`ofam.dev/o-archtest` is strictly for architecture tests).
- **Zero circular dependencies back to `mabuchii` or `o-term`:** never import `mabuchii`, `o-term`, `o-tui`, or `o-gitkit`.
- **Keep domain work in its owner:** PTY/VT multiplexing belongs in `o-term`; git CLI execution and worktree orchestration belong in `o-gitkit`; host telemetry/audio/IPC belong in `o-hostkit`; Mabuchii store records, pipelines, and UI belong in `mabuchii`. Reusable harness specs, transcript parsing, quota collection, secret/policy checks, retry/bisect/stagger, and GitHub PR watching belong HERE first, then get bumped in `o-term` and `mabuchii`.

## 2. Constitutional Laws & Architectural Principles (Zero Exceptions)

Every change in `o-agentkit` MUST uphold the o-family foundations:
1. **Complete Transparency:** Zero hidden concepts, hidden fields, or hidden behavior. Never add hiding/omission props (`FormHidden`, `Hidden`, `OmitFrom*`, `HideIn*`, `SkipIn*`, `InternalOnly`).
2. **The Enabling Principle:** Expose harness capabilities, transcript data, and policy signals cleanly; never impose arbitrary restrictions or artificial read-only/CRUD barriers.
3. **The Only Exception Is No Exceptions (Instances Are Data, Code Is Only the System):** Every harness specification, checker rule, and mapping belongs in data (e.g., embedded JSON specs in `harnesses`, declarative rules in `checker`), never ad-hoc Go `switch harness` special cases.
4. **Stop Looking for Limitations:** Never invent limitations or special-case bridges. If you hit an apparent limitation, stop and document it for the owner before writing code.
- **Data-From-Behavior:** Keep parsers, collectors, classifiers, and rule engines pure/deterministic and separate from app storage or UI presentation.
- **3-Bucket Rule:** Never hardcode magic policy numbers (retry budgets, silence timeouts, stagger delays, truncation caps) without caller-configurable fields/options; never embed hardcoded UI key hints or TUI copy.
- **Strict Encapsulation:** Zero exported mutable state fields on stateful structs, zero cross-receiver private field access, method-only boundaries (enforced by `archtest_test.go`).

## 3. Reviewer Mandate

Reviewers (human or agent) MUST actively audit every diff for:
- Constitutional Law violations (hidden fields/behavior, artificial restrictions, Go special cases where data specs belong, unapproved limitations)
- Principle regressions (magic policy numbers without config hooks, Data-From-Behavior leaks, secret leakage in logs/errors, race conditions)
- Encapsulation leaks or dependency-boundary violations (adding third-party runtime deps, importing `mabuchii`/`o-term`/`o-tui`)
- Misplaced ownership (Mabuchii store/UI logic pushed into `o-agentkit`, or reusable harness/transcript/usage/secrets/recover/github logic duplicated in `mabuchii/internal/`)

Flag any violation as **`REVISE`** with file, line, violated rule, and required fix.

## 4. Build, Test & Release Convention

```bash
gofmt -l .   # must print nothing
GOWORK=off GOFLAGS=-trimpath ~/bin/heavy bash -c 'go vet ./... && go test -race -count=1 ./...'
```

- Regenerate `API.md` when exported APIs change: `go run ofam.dev/o-archtest/cmd/apidoc@latest -root . -out API.md`.
- Commit cleanly on `main`, tag semver (`vX.Y.Z`), push `main` and the tag, then bump `ofam.dev/o-agentkit` in `~/proj/o-term` and `~/proj/mabuchii`.
