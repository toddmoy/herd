# herd

Multi-repo status and sync. One command, all your repos.

## Philosophy

**Terse by default.** No output means nothing to worry about. When there is output, every character earns its place. Scan 30 repos in under a second.

**Zero config works.** Point it at a directory of repos — or let it find them. A herdfile is there when you want repeatability, not because you need it.

**Unix citizen.** Output is grep-able, pipe-able, scriptable. `herd` plays well in a chain. Human-friendly when interactive, machine-friendly when not.

## UX Model

```
herd                     # status of all repos (default command)
herd status              # same thing, explicit
herd pull                # pull all repos
herd ls                  # list repo paths, one per line (for piping)
```

That's it. Three commands. The rest is flags and pipes.

## Output Design

### `herd` / `herd status`

Interactive terminal — styled table:

```
REPO          BRANCH    STATUS   SYNC
api           main      clean    ✓
frontend      main      dirty    ↓3
cli-tool      feat/auth dirty    ↑2 ↓1
lib           main      clean    no upstream
```

Colors: clean=green, dirty=yellow, branch main=dim, branch other=purple. No color when piped (auto-detected) or `--no-color`.

Non-interactive (piped) — tab-separated, no headers, no color:

```
api	main	clean	up-to-date
frontend	main	dirty	behind 3
cli-tool	feat/auth	dirty	ahead 2 behind 1
lib	main	clean	no-upstream
```

This makes `herd | grep dirty` or `herd | awk '{print $1}'` work naturally.

### `herd pull`

Streams results as they complete:

```
✓ api          Already up to date
✓ frontend     Fast-forward, 3 commits
✗ cli-tool     CONFLICT in src/main.go
✓ lib          Already up to date
```

Exit 0 if all succeed. Exit 1 if any fail. Stderr gets errors.

### `herd ls`

One absolute path per line. Exists purely for composition:

```
herd ls | xargs -I{} git -C {} stash list
herd ls | xargs -P4 -I{} git -C {} fetch
herd ls | grep frontend | xargs -I{} git -C {} log --oneline -5
```

## Repo Discovery

Precedence, highest first:

1. **stdin** — piped paths, one per line (`echo ~/Code/api | herd status`)
2. **`--file <path>`** — explicit herdfile
3. **`.herdfile`** in CWD — project-level
4. **`~/.herdfile`** — user global
5. **Scan CWD** — immediate subdirs containing `.git`

Stdin lets you compose: `herd ls | grep -v legacy | herd pull`.

### `.herdfile` format

Plain text. One path per line. `~` and `$ENV_VARS` expanded. `#` comments. Blank lines ignored.

```
# work
~/Code/api
~/Code/frontend

# oss
~/OSS/cli-tool
$GOPATH/src/lib
```

## Flags

```
Global:
  -d, --dir <path>       Target directory (default: CWD)
  -f, --file <path>      Explicit herdfile
      --no-color         Force plain output

Status:
      --dirty            Only show dirty repos
      --ahead            Only show repos ahead of upstream
      --behind           Only show repos behind upstream

Pull:
      --dry-run          Show what would be pulled, don't pull
```

Filters compose: `herd --dirty --behind` shows repos that are both dirty and behind.

## Exit Codes

| Code | Meaning |
|------|---------|
| 0    | All repos clean / all pulls succeeded |
| 1    | Some repos dirty / some pulls failed |
| 2    | No repos found / bad arguments |

Meaningful exit codes enable: `herd status && echo "all clean" || echo "needs attention"`.

## Concurrency

- Status: 8-worker pool. Local git ops only — no network, instant.
- Pull: 4-worker pool. Network-bound, be polite.
- One repo failing never aborts the run.

## Error Handling

- Per-repo errors reported inline, never abort the batch.
- Zero repos found → short message to stderr, exit 2.
- Bad herdfile path → error to stderr, exit 2.
- Pull conflicts → report the repo and continue.

## Tech

- **Go** — single binary, no runtime
- **cobra** — CLI framework
- **lipgloss** — styled terminal output (table, colors)
- **os/exec** → git — no git library, just shelling out

### Git commands

| Data         | Command                                                  |
|--------------|----------------------------------------------------------|
| Branch       | `git rev-parse --abbrev-ref HEAD`                        |
| Dirty        | `git status --porcelain` (non-empty = dirty)             |
| Ahead/behind | `git rev-list --left-right --count HEAD...@{upstream}`   |
| Pull         | `git pull`                                               |

## Project Structure

```
main.go              # entry point
cmd/
  root.go            # cobra root, global flags
  status.go          # status command
  pull.go            # pull command
  ls.go              # ls command
internal/
  git/
    git.go           # RunGit(dir, args...) exec helper
    repo.go          # RepoInfo, Discover(), Inspect()
    repo_test.go
  ui/
    table.go         # lipgloss table renderer
    plain.go         # tab-separated plain output
```

## Build Order

1. `internal/git/git.go` — RunGit helper
2. `internal/git/repo.go` — RepoInfo, Discover, Inspect
3. `internal/git/repo_test.go` — tests with temp git repos
4. `cmd/root.go` — root command, global flags
5. `cmd/status.go` + `internal/ui/table.go` + `internal/ui/plain.go`
6. `cmd/pull.go`
7. `cmd/ls.go`
8. `main.go`

## Future (not MVP)

- `herd status --fetch` — fetch before reporting sync state
- `herd pull <name>...` — pull only named repos
- `--recursive` / `-r` — discover repos N levels deep
- `herd tui` — interactive Bubble Tea mode
- Configurable columns, stash count, config file
