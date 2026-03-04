# herd

Multi-repo status and sync. One command, all your repos.

## Install

```
go install github.com/toddmoy/herd@latest
```

Or build from source:

```
git clone https://github.com/toddmoy/herd.git
cd herd
go build -o herd .
```

## Usage

```
herd                          # status of all repos (default)
herd status                   # same thing
herd pull                     # pull all repos concurrently
herd ls                       # list repo paths (for piping)
```

### Status

Run `herd` in a directory containing git repos:

```
$ herd
REPO          BRANCH    STATUS   SYNC
api           main      clean    ✓
frontend      main      dirty    ↓3
cli-tool      feat/auth dirty    ↑2 ↓1
lib           main      clean    no upstream
```

Columns:

| Column | Values | Meaning |
|--------|--------|---------|
| REPO | directory name | basename of the repo path |
| BRANCH | branch name | current checked-out branch |
| STATUS | `clean` / `dirty` | whether the working tree has uncommitted changes (modified, staged, or untracked files) |
| SYNC | `✓` / `↑N` / `↓N` / `no upstream` | position relative to the upstream tracking branch |

Filter with flags:

```
herd --dirty              # only dirty repos
herd --behind             # only repos behind upstream
herd --dirty --behind     # both conditions must match
```

When piped, output is tab-separated with no headers — ready for `grep`, `awk`, `cut`:

```
$ herd | grep dirty
frontend	main	dirty	behind 3
cli-tool	feat/auth	dirty	ahead 2 behind 1
```

### Pull

```
$ herd pull
✓ api            Already up to date
✓ frontend       Fast-forward, 3 commits
✗ cli-tool       CONFLICT in src/main.go
✓ lib            Already up to date
```

Preview first with `--dry-run`:

```
herd pull --dry-run
```

### Ls

Outputs one absolute path per line. Built for composition:

```
herd ls | xargs -I{} git -C {} stash list
herd ls | xargs -P4 -I{} git -C {} fetch
herd ls | grep frontend | xargs -I{} git -C {} log --oneline -5
```

## Repo Discovery

Herd finds repos automatically. Precedence (first match wins):

1. **stdin** — pipe paths in (`echo ~/Code/api | herd status`)
2. **`--file <path>`** — explicit herdfile
3. **`.herdfile`** in current directory
4. **`~/.herdfile`** — global default
5. **Scan current directory** — immediate subdirs containing `.git`

### Herdfile format

Plain text, one path per line. Supports `~`, `$ENV_VARS`, `#` comments, blank lines.

```
# work
~/Code/api
~/Code/frontend

# open source
~/OSS/cli-tool
$GOPATH/src/lib
```

## Flags

```
Global:
  -d, --dir <path>       Target directory (default: CWD)
  -f, --file <path>      Explicit herdfile path
      --no-color         Disable styled output

Status:
      --dirty            Only show dirty repos
      --ahead            Only show repos ahead of upstream
      --behind           Only show repos behind upstream

Pull:
      --dry-run          Show what would be pulled, don't pull
```

## Exit Codes

| Code | Meaning |
|------|---------|
| 0    | All clean / all pulls succeeded |
| 1    | Some dirty / some pulls failed |
| 2    | No repos found / bad arguments |

Use in scripts: `herd && echo "all clean" || echo "needs attention"`

## Composability

Herd is designed to work in Unix pipelines:

```bash
# Pull only repos that are behind
herd ls | xargs -I{} sh -c 'cd {} && git rev-list --count HEAD..@{upstream} 2>/dev/null | grep -v ^0' && herd pull

# Pipe repo list between herd commands
herd ls | grep -v legacy | herd pull

# Run any git command across all repos
herd ls | xargs -P4 -I{} git -C {} fetch --prune
```
