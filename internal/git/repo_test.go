package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// helper: create a temp git repo with one commit
func makeRepo(t *testing.T, name string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	os.MkdirAll(dir, 0o755)
	run(t, dir, "git", "init")
	run(t, dir, "git", "config", "user.email", "test@test.com")
	run(t, dir, "git", "config", "user.name", "Test")
	writeFile(t, filepath.Join(dir, "README.md"), "# "+name)
	run(t, dir, "git", "add", ".")
	run(t, dir, "git", "commit", "-m", "init")
	return dir
}

func run(t *testing.T, dir, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v failed: %s\n%s", name, args, err, out)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestInspect_Clean(t *testing.T) {
	repo := makeRepo(t, "clean-repo")
	info := Inspect(repo)

	if info.Error != nil {
		t.Fatalf("unexpected error: %v", info.Error)
	}
	if info.Branch != "main" && info.Branch != "master" {
		t.Errorf("expected main or master, got %q", info.Branch)
	}
	if info.Dirty {
		t.Error("expected clean repo")
	}
	if info.Name != "clean-repo" {
		t.Errorf("expected name clean-repo, got %q", info.Name)
	}
	// no upstream configured
	if info.Ahead != -1 {
		t.Errorf("expected ahead=-1 (no upstream), got %d", info.Ahead)
	}
	if info.SyncStatus() != "no-upstream" {
		t.Errorf("expected no-upstream, got %q", info.SyncStatus())
	}
}

func TestInspect_Dirty(t *testing.T) {
	repo := makeRepo(t, "dirty-repo")
	writeFile(t, filepath.Join(repo, "new.txt"), "uncommitted")

	info := Inspect(repo)
	if !info.Dirty {
		t.Error("expected dirty repo")
	}
	if info.StatusLabel() != "dirty" {
		t.Errorf("expected dirty label, got %q", info.StatusLabel())
	}
}

func TestDiscover_ScanDir(t *testing.T) {
	parent := t.TempDir()
	makeRepoIn(t, parent, "alpha")
	makeRepoIn(t, parent, "beta")
	// non-repo dir
	os.MkdirAll(filepath.Join(parent, "not-a-repo"), 0o755)

	paths, err := Discover(DiscoverOptions{Dir: parent})
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 2 {
		t.Fatalf("expected 2 repos, got %d: %v", len(paths), paths)
	}
}

func TestDiscover_Herdfile(t *testing.T) {
	parent := t.TempDir()
	repo1 := makeRepoIn(t, parent, "one")
	repo2 := makeRepoIn(t, parent, "two")

	herdfile := filepath.Join(parent, ".herdfile")
	writeFile(t, herdfile, "# repos\n"+repo1+"\n"+repo2+"\n")

	paths, err := Discover(DiscoverOptions{File: herdfile})
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 2 {
		t.Fatalf("expected 2 repos, got %d", len(paths))
	}
}

func TestDiscover_Stdin(t *testing.T) {
	parent := t.TempDir()
	repo := makeRepoIn(t, parent, "piped")

	stdin := strings.NewReader(repo + "\n")
	paths, err := Discover(DiscoverOptions{Stdin: stdin})
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 1 || paths[0] != repo {
		t.Fatalf("expected [%s], got %v", repo, paths)
	}
}

func TestInspectAll(t *testing.T) {
	parent := t.TempDir()
	r1 := makeRepoIn(t, parent, "a")
	r2 := makeRepoIn(t, parent, "b")

	results := InspectAll([]string{r1, r2}, 2)
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	for _, r := range results {
		if r.Error != nil {
			t.Errorf("repo %s error: %v", r.Name, r.Error)
		}
	}
}

func makeRepoIn(t *testing.T, parent, name string) string {
	t.Helper()
	dir := filepath.Join(parent, name)
	os.MkdirAll(dir, 0o755)
	run(t, dir, "git", "init")
	run(t, dir, "git", "config", "user.email", "test@test.com")
	run(t, dir, "git", "config", "user.name", "Test")
	writeFile(t, filepath.Join(dir, "README.md"), "# "+name)
	run(t, dir, "git", "add", ".")
	run(t, dir, "git", "commit", "-m", "init")
	return dir
}
