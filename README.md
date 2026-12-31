<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner-dark.svg">
    <img alt="o-gitkit" src="assets/banner-light.svg" width="760">
  </picture>
  <br>
  <a href="https://github.com/ofamtools/o-gitkit/releases"><img alt="Latest release" src="https://img.shields.io/github/v/release/ofamtools/o-gitkit"></a>
  <a href="https://pkg.go.dev/github.com/ofamtools/o-gitkit"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/ofamtools/o-gitkit.svg"></a>
  <a href="go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/ofamtools/o-gitkit"></a>
  <a href="https://ofam.dev/"><img alt="ofam.dev" src="https://img.shields.io/badge/ofam.dev-o--gitkit-ffb43a?labelColor=2a1a12"></a>
</p>

<p align="center">
  Standard-library-only Go git CLI runner with guaranteed timeouts, clean environment isolation, process-group teardown, NUL-delimited parsers, a 9-method <code>Kit</code> facade, and crash-safe multi-branch worktree orchestration.
</p>

Module `github.com/ofamtools/o-gitkit` · requires Go 1.26 or newer · zero external dependencies · see [API.md](API.md) for the complete agent-readable API reference.

## Install

```sh
go get github.com/ofamtools/o-gitkit@latest
```

## Package Map

| Package | Import Path | Responsibility |
| --- | --- | --- |
| `gitkit` | `github.com/ofamtools/o-gitkit` | Guaranteed-timeout `Runner`, `CleanEnv` isolation, NUL-delimited (`-z`) parsers (`ParseStatusZ`, `ParseStatusV2Z`, `ParseDiffNamesZ`), and 9-method `Kit` facade |
| `worktree` | `github.com/ofamtools/o-gitkit/worktree` | Multi-branch `Repo` orchestration: in-memory `CheckClash`, ordered `MergeSet`/`LetGo`, `BringIn`/`FinishMerge`, atomic `Push`, version tags, post-release cleanup, and O(log N) `FindBreaking` bisect |

## Architecture

```mermaid
flowchart LR
  Caller["Caller / Pipeline"] --> Kit["gitkit.Kit (9-Method Facade)"]
  Caller --> Worktree["worktree.Repo (Multi-Branch Workflows)"]
  Worktree --> Runner["gitkit.Runner (Timeouts & Process Groups)"]
  Kit --> Runner
  Runner --> CleanEnv["CleanEnv & -z Parsers"]
  CleanEnv --> GitCLI["git Subprocess"]
```

## Quick Start

Inspect worktree status through `Kit` and check candidate branches for clashes in memory without modifying the repository:

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	gitkit "github.com/ofamtools/o-gitkit"
	"github.com/ofamtools/o-gitkit/worktree"
)

func main() {
	ctx := context.Background()
	runner := gitkit.NewRunner(gitkit.WithTimeout(15 * time.Second))
	kit := gitkit.NewKit(".", runner)

	status, err := kit.Status(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("branch=%s dirty=%v changed=%d\n", status.Branch, status.Dirty(), status.Changed())

	repo := worktree.In(".", "")
	clashes, err := repo.CheckClash(ctx, "origin/main", []string{"feat/a", "feat/b"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("clashes=%d\n", len(clashes))
}
```

## Design Principles & Testing

- **Zero external dependencies:** Built purely on the Go standard library (`os/exec`, `context`, `bytes`, `syscall`).
- **Hermetic git execution:** `Runner` disables `core.fsmonitor`, strips repo-redirecting and prompt/locale variables via `CleanEnv` (`LC_ALL=C`, `GIT_TERMINAL_PROMPT=0`, `GIT_OPTIONAL_LOCKS=0`), isolates child process groups, and enforces graceful `SIGTERM` to `SIGKILL` teardown.
- **Crash-safe & non-destructive workflows:** `RemoveWorktree` writes a backup ref under `refs/gitkit/kept/` before removing a checkout, `CheckClash` and `PreviewMerge` operate in memory via `git merge-tree`, `Push` sends branches and tags atomically, and `FindBreaking` gates external commands through `AskFirst`.

```sh
go test -race ./...
```

## In the o-family

Part of the [ofam.dev](https://ofam.dev/) stack of modular Go libraries powering [mabuchii](https://ofam.dev/mabuchii/).
