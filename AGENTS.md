# o-gitkit — Agent Instructions

Module: `github.com/ofamtools/o-gitkit` (Go 1.26+)

## 1. What This Package Owns (vs `mabuchii` & Sibling `o-*` Libraries)

`o-gitkit` owns standard-library-only git CLI execution, structured parsers, and crash-safe multi-branch worktree orchestration across its 2 packages:
- `github.com/ofamtools/o-gitkit` (`gitkit`) — Guaranteed-timeout `Runner`, `CleanEnv` isolation, process-group teardown, NUL-delimited (`-z`) parsers (`ParseStatusZ`, `ParseStatusV2Z`, `ParseDiffNamesZ`), and the 9-method `Kit` facade
- `github.com/ofamtools/o-gitkit/worktree` — Multi-branch `Repo` orchestration: in-memory `CheckClash`, ordered `MergeSet`/`LetGo`, `BringIn`/`FinishMerge`, atomic `Push`, version tags, post-release cleanup, and O(log N) `FindBreaking` bisect

**Dependency & ownership boundaries:**
- **Zero external dependencies:** keep `o-gitkit` 100% Go standard-library-only.
- **Zero circular dependencies back to `mabuchii`:** never import `mabuchii` or any app-level package.
- **Keep domain work in its owner:** GitHub API/GraphQL and `gh` CLI belong in `o-agentkit/github` and `o-agentkit/ghcli`; host process/disk monitoring belongs in `o-hostkit`; Mabuchii release queue state, pipelines, and UI belong in `mabuchii`. Reusable git execution, `-z` parsing, and worktree/merge/clash/bisect orchestration belong HERE first, then get bumped in `mabuchii`.

## 2. Constitutional Laws & Architectural Principles (Zero Exceptions)

Every change in `o-gitkit` MUST uphold the o-family foundations:
1. **Complete Transparency:** Zero hidden concepts, hidden fields, or hidden behavior. Never add hiding/omission props (`FormHidden`, `Hidden`, `OmitFrom*`, `HideIn*`, `SkipIn*`, `InternalOnly`).
2. **The Enabling Principle:** Expose clean git/worktree capabilities and structured results; never impose arbitrary restrictions or hide raw diagnostics.
3. **The Only Exception Is No Exceptions (Instances Are Data, Code Is Only the System):** Drive branch sets, tag patterns, remote names, and merge strategies from caller-supplied data/config rather than hardcoded repo or branch special cases.
4. **Stop Looking for Limitations:** Never invent limitations or workarounds out of assumptions. If you hit an apparent limitation, stop and document it for the owner before writing code.
- **Data-From-Behavior:** Separate pure parsers (`parse.go`) and immutable result value types from subprocess execution (`runner.go`, `worktree/`).
- **3-Bucket Rule:** Never hardcode magic policy numbers (command timeouts, clash limits, retry counts, batch caps) without caller-configurable fields/options; never embed hardcoded UI key hints or app copy.
- **Strict Encapsulation:** Zero exported mutable state fields on stateful structs (`Runner`, `Kit`, `Repo`), zero cross-receiver private field access, method-only boundaries, and full race safety (`-race`).

## 3. Reviewer Mandate

Reviewers (human or agent) MUST actively audit every diff for:
- Constitutional Law violations (hidden state/behavior, artificial restrictions, hardcoded repo/branch special cases, unapproved limitations)
- Principle regressions (unguarded git subprocesses without timeouts/process-group teardown, non-NUL fragile parsing, magic policy numbers without configuration, Data-From-Behavior leaks)
- Encapsulation leaks or dependency-boundary violations (introducing external deps, importing `mabuchii`)
- Misplaced ownership (Mabuchii queue/pipeline policy pushed into `o-gitkit`, or reusable git runner/parser/worktree logic duplicated in `mabuchii/internal/`)

Flag any violation as **`REVISE`** with file, line, violated rule, and required fix.

## 4. Build, Test & Release Convention

```bash
gofmt -l .   # must print nothing
GOWORK=off GOFLAGS=-trimpath ~/bin/heavy bash -c 'go vet ./... && go test -race -count=1 ./...'
```

- Regenerate `API.md` when exported APIs change: `go run ofam.dev/o-archtest/cmd/apidoc@latest -root . -out API.md`.
- Commit cleanly on `main`, tag semver (`vX.Y.Z`), push `main` and the tag, then bump `github.com/ofamtools/o-gitkit` in `~/proj/mabuchii`.
