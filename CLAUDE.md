# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Test

```bash
go build -o herd .          # build binary
go test ./...               # run all tests
go test ./internal/git      # run a specific package's tests
go test ./internal/git -run TestInspect_Clean  # run a single test
```

## Architecture

Three-layer design: CLI commands → git operations → UI rendering.

**cmd/** — Cobra commands. `root.go` defines global flags and defaults bare `herd` to `runStatus`. Status filter flags (`--dirty`, `--ahead`, `--behind`) are registered on both root and status commands so `herd --dirty` and `herd status --dirty` behave identically.

**internal/git/** — All git interaction. `RunGit()` shells out to git (no git library). `Discover()` finds repos via precedence chain: stdin → `--file` → `.herdfile` in CWD → `~/.herdfile` → scan CWD for `.git` subdirs. `Inspect()` gathers branch/dirty/ahead-behind per repo. `InspectAll()` runs inspection concurrently with a fixed worker pool, preserving input order in the results array.

**internal/ui/** — Output formatting. `table.go` renders styled lipgloss tables for interactive terminals. `plain.go` renders tab-separated output for pipes. The command layer auto-detects TTY via `go-isatty` and picks the right renderer.

## Key Patterns

- **Exit codes are set via package-level `exitCode` var** in `cmd/`, not `os.Exit()` in handlers. `Execute()` in root.go calls `os.Exit(exitCode)` once at the end.
- **Concurrency**: status uses 8-worker pool (local git ops), pull uses 4-worker pool (network-bound). Worker pools use a semaphore channel pattern.
- **Per-repo errors never abort the batch** — stored in `RepoInfo.Error`, reported inline.
- **`discoverOpts()`** in status.go is shared by all commands to build discovery options from global flags + stdin detection.
- **Ahead=-1** signals "no upstream configured" (distinct from ahead=0/behind=0 which means up-to-date).

## Tests

Tests in `internal/git/repo_test.go` create real temp git repos using `t.TempDir()`. Helper functions `makeRepo()`/`makeRepoIn()` initialize repos with a commit. No mocks — tests run actual git commands.
