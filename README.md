# o-gitkit

Standard-library-only Go git CLI runner with guaranteed timeouts, clean environment isolation, process-group teardown, NUL-delimited (`-z`) parsers, and a 9-method `Kit` facade.

## Install

```bash
go get github.com/ofamtools/o-gitkit
```

## Overview

- **Zero external dependencies** (Go standard library only).
- **`Runner`**: executes `git` with `-c core.fsmonitor=false`, `CleanEnv` (strips `GIT_DIR`, `GIT_WORK_TREE`, `GIT_INDEX_FILE`, `GIT_COMMON_DIR`, `GIT_OBJECT_DIRECTORY`, trace/prompt/locale vars; sets `LC_ALL=C`, `GIT_TERMINAL_PROMPT=0`, `GIT_OPTIONAL_LOCKS=0`), dedicated process group (`Setsid: true`), and graceful `SIGTERM` → `SIGKILL` teardown on timeout or cancellation.
  - `Run(ctx, dir, args...) (Result, error)`
  - `Exec(ctx, Call) (Result, error)`
  - `ReadLimit(ctx, Call, limit) (out []byte, cut bool, err error)`
  - `Stream(ctx, Call, consume func(io.Reader) error) error`
  - `StatusZ(ctx, dir, extraArgs...) ([]StatusEntry, error)`
  - `DiffNamesZ(ctx, dir, extraArgs...) ([]string, error)`
- **NUL-delimited parsers**: `SplitNUL`, `ParseDiffNamesZ`, `ParseStatusZ`, `ParseStatusV2Z`.
- **`Kit` facade (`NewKit(dir, runner)`)**: `Status`, `Files`, `Diff`, `Log`, `Commit`, `AddWorktree`, `RemoveWorktree`, `PreviewMerge`, `Merge`.
