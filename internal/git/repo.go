package git

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

// RepoInfo holds the inspected state of a single git repository.
type RepoInfo struct {
	Path   string // absolute path
	Name   string // directory basename
	Branch string
	Dirty  bool
	Ahead  int
	Behind int
	Error  error
}

// SyncStatus returns a human-readable sync description.
func (r *RepoInfo) SyncStatus() string {
	if r.Error != nil {
		return "error"
	}
	if r.Ahead == -1 {
		return "no-upstream"
	}
	if r.Ahead == 0 && r.Behind == 0 {
		return "up-to-date"
	}
	parts := []string{}
	if r.Ahead > 0 {
		parts = append(parts, fmt.Sprintf("ahead %d", r.Ahead))
	}
	if r.Behind > 0 {
		parts = append(parts, fmt.Sprintf("behind %d", r.Behind))
	}
	return strings.Join(parts, " ")
}

// SyncSymbol returns a compact symbol for styled table output.
func (r *RepoInfo) SyncSymbol() string {
	if r.Error != nil {
		return "error"
	}
	if r.Ahead == -1 {
		return "no upstream"
	}
	if r.Ahead == 0 && r.Behind == 0 {
		return "✓"
	}
	parts := []string{}
	if r.Ahead > 0 {
		parts = append(parts, fmt.Sprintf("↑%d", r.Ahead))
	}
	if r.Behind > 0 {
		parts = append(parts, fmt.Sprintf("↓%d", r.Behind))
	}
	return strings.Join(parts, " ")
}

// StatusLabel returns "clean" or "dirty".
func (r *RepoInfo) StatusLabel() string {
	if r.Dirty {
		return "dirty"
	}
	return "clean"
}

// Inspect populates a RepoInfo by running git commands against the repo.
func Inspect(path string) RepoInfo {
	info := RepoInfo{
		Path: path,
		Name: filepath.Base(path),
	}

	branch, err := RunGit(path, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		info.Error = fmt.Errorf("not a git repo or no commits")
		return info
	}
	info.Branch = branch

	porcelain, _ := RunGit(path, "status", "--porcelain")
	info.Dirty = porcelain != ""

	leftRight, err := RunGit(path, "rev-list", "--left-right", "--count", "HEAD...@{upstream}")
	if err != nil {
		info.Ahead = -1 // no upstream
		return info
	}
	parts := strings.Fields(leftRight)
	if len(parts) == 2 {
		info.Ahead, _ = strconv.Atoi(parts[0])
		info.Behind, _ = strconv.Atoi(parts[1])
	}

	return info
}

// InspectAll inspects repos concurrently with the given worker count.
func InspectAll(paths []string, workers int) []RepoInfo {
	results := make([]RepoInfo, len(paths))
	var wg sync.WaitGroup
	ch := make(chan int, len(paths))

	for i := range paths {
		ch <- i
	}
	close(ch)

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range ch {
				results[i] = Inspect(paths[i])
			}
		}()
	}

	wg.Wait()
	return results
}

// DiscoverOptions configures repo discovery.
type DiscoverOptions struct {
	Stdin    io.Reader // if non-nil and not a terminal, read paths from here
	File     string    // explicit herdfile path (--file flag)
	Dir      string    // target directory (--dir flag or CWD)
}

// Discover finds repo paths using the precedence: stdin > --file > .herdfile > ~/.herdfile > scan CWD.
func Discover(opts DiscoverOptions) ([]string, error) {
	// 1. stdin (if data is being piped)
	if opts.Stdin != nil {
		paths := readLines(opts.Stdin)
		if len(paths) > 0 {
			return resolvePaths(paths)
		}
	}

	// 2. explicit --file
	if opts.File != "" {
		return readHerdfile(opts.File)
	}

	dir := opts.Dir
	if dir == "" {
		var err error
		dir, err = os.Getwd()
		if err != nil {
			return nil, err
		}
	}

	// 3. .herdfile in target dir
	local := filepath.Join(dir, ".herdfile")
	if _, err := os.Stat(local); err == nil {
		return readHerdfile(local)
	}

	// 4. ~/.herdfile
	home, err := os.UserHomeDir()
	if err == nil {
		global := filepath.Join(home, ".herdfile")
		if _, err := os.Stat(global); err == nil {
			return readHerdfile(global)
		}
	}

	// 5. scan target dir for immediate subdirs with .git
	return scanDir(dir)
}

func readHerdfile(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("cannot open herdfile: %w", err)
	}
	defer f.Close()
	lines := readLines(f)
	return resolvePaths(lines)
}

func readLines(r io.Reader) []string {
	var lines []string
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		lines = append(lines, line)
	}
	return lines
}

func resolvePaths(raw []string) ([]string, error) {
	var resolved []string
	for _, p := range raw {
		p = os.ExpandEnv(p)
		if strings.HasPrefix(p, "~") {
			home, err := os.UserHomeDir()
			if err != nil {
				return nil, err
			}
			p = filepath.Join(home, p[1:])
		}
		abs, err := filepath.Abs(p)
		if err != nil {
			continue
		}
		resolved = append(resolved, abs)
	}
	return resolved, nil
}

func scanDir(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("cannot read directory: %w", err)
	}

	var repos []string
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		candidate := filepath.Join(dir, e.Name())
		gitDir := filepath.Join(candidate, ".git")
		if fi, err := os.Stat(gitDir); err == nil && fi.IsDir() {
			repos = append(repos, candidate)
		}
	}
	return repos, nil
}
