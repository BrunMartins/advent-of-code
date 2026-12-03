package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// hookRepo creates a throwaway git repo with the tooling, the pre-commit hook
// and one puzzle day, and returns helpers to run commands in it.
//   - A fake date command reads the README timestamp from $FAKE_NOW.
//   - santas-elf talks to a fake adventofcode.com (see fakeAOC) whose star
//     counts the test controls.
type hookRepo struct {
	t   *testing.T
	dir string
	env []string
	aoc *fakeAOCServer
}

func newHookRepo(t *testing.T) *hookRepo {
	t.Helper()
	for _, tool := range []string{"git", "bash", "go"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not available", tool)
		}
	}
	realDate, err := exec.LookPath("date")
	if err != nil {
		t.Skip("date not available")
	}

	dir := t.TempDir()
	binDir := t.TempDir()
	fakeDate := "#!/bin/sh\nif [ -n \"$FAKE_NOW\" ] && [ \"$1\" = '+%B %d, %Y at %H:%M' ]; then echo \"$FAKE_NOW\"; else exec " + realDate + " \"$@\"; fi\n"
	writeTestFile(t, filepath.Join(binDir, "date"), fakeDate, 0755)

	aoc := fakeAOC(t, map[int]string{1: "one star"})

	r := &hookRepo{t: t, dir: dir, aoc: aoc, env: append(os.Environ(),
		"AOC_BASE_URL="+aoc.URL,
		"PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"GIT_CONFIG_GLOBAL=/dev/null", // ignore the user's own git config (signing, hooks, ...)
		"GIT_CONFIG_NOSYSTEM=1",
		"FAKE_NOW=December 01, 2026 at 10:00",
	)}

	for _, f := range []string{"aoc-readme.sh", "santas-elf.go", "go.mod", filepath.Join(".githooks", "pre-commit")} {
		content, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		writeTestFile(t, filepath.Join(dir, f), string(content), 0755)
	}
	// Like the real repo, the token and progress files are not committed.
	writeTestFile(t, filepath.Join(dir, ".gitignore"), ".AOC_TOKEN\ncompleted\npuzzleName\n", 0644)
	writeTestFile(t, filepath.Join(dir, ".AOC_TOKEN"), fakeToken+"\n", 0600)
	writeTestFile(t, filepath.Join(dir, "2024", "day01", "puzzleName"), "Day 1: Test Puzzle", 0644)
	writeTestFile(t, filepath.Join(dir, "2024", "day01", "completed"), "0", 0644)
	writeTestFile(t, filepath.Join(dir, "2024", "day01", "day1.js"), "// solution\n", 0644)

	r.git("init", "-q", "-b", "master")
	r.git("config", "user.name", "Test")
	r.git("config", "user.email", "test@example.com")
	r.git("config", "core.hooksPath", ".githooks")
	return r
}

func writeTestFile(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func (r *hookRepo) run(name string, args ...string) string {
	r.t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = r.dir
	cmd.Env = r.env
	out, err := cmd.CombinedOutput()
	if err != nil {
		r.t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, out)
	}
	return string(out)
}

func (r *hookRepo) git(args ...string) string {
	r.t.Helper()
	return r.run("git", args...)
}

// commit stages everything, commits, and returns the files in the new commit
// and the hook's output.
func (r *hookRepo) commit(msg string) ([]string, string) {
	r.t.Helper()
	r.git("add", "-A")
	out := r.git("commit", "-q", "-m", msg)
	return strings.Fields(r.git("show", "--name-only", "--format=", "HEAD")), out
}

func contains(list []string, s string) bool {
	for _, item := range list {
		if item == s {
			return true
		}
	}
	return false
}

func TestHookCommitsGeneratedReadme(t *testing.T) {
	r := newHookRepo(t)

	// First commit: stars are refreshed (0 -> 1 from the fake site), and
	// README.md is generated and included.
	files, out := r.commit("first")
	if !contains(files, "README.md") {
		t.Fatalf("first commit should include README.md, got %v\n%s", files, out)
	}
	readme := readFile(t, filepath.Join(r.dir, "README.md"))
	if !strings.Contains(readme, "Day 1: Test Puzzle | ★☆") {
		t.Errorf("README.md does not show the refreshed star:\n%s", readme)
	}
	for _, want := range []string{
		"pre-commit: refreshing your stars from adventofcode.com...",
		"2024: 1/2 stars across 1 days",
		"pre-commit: regenerating README.md...",
		"pre-commit: README.md added to the commit",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("hook output does not contain %q:\n%s", want, out)
		}
	}

	// Later commit with no progress change: only the timestamp would differ, so
	// README.md stays out of the commit and the working tree stays clean.
	r.env = append(r.env, "FAKE_NOW=December 02, 2026 at 11:30")
	writeTestFile(t, filepath.Join(r.dir, "notes.txt"), "unrelated change\n", 0644)
	files, out = r.commit("unrelated")
	if contains(files, "README.md") {
		t.Errorf("a commit without progress changes should not include README.md, got %v", files)
	}
	if !strings.Contains(out, "pre-commit: no progress changes, README.md left as is") {
		t.Errorf("hook output should say README.md was left as is:\n%s", out)
	}
	if status := r.git("status", "--porcelain"); status != "" {
		t.Errorf("working tree should be clean after the commit, got:\n%s", status)
	}

	// Earning a star on the site changes the README, so it is committed again.
	r.aoc.setStars(map[int]string{1: "two stars"})
	writeTestFile(t, filepath.Join(r.dir, "notes.txt"), "another change\n", 0644)
	files, out = r.commit("second star")
	if !contains(files, "README.md") {
		t.Errorf("a commit after a progress change should include README.md, got %v", files)
	}
	if !strings.Contains(out, "pre-commit: progress changed, README.md added to the commit") {
		t.Errorf("hook output should say README.md was added:\n%s", out)
	}
	if committed := r.git("show", "HEAD:README.md"); !strings.Contains(committed, "Day 1: Test Puzzle | ★★") {
		t.Errorf("committed README.md does not show the new star:\n%s", committed)
	}
}

func TestHookAbortsWhenRefreshFails(t *testing.T) {
	r := newHookRepo(t)
	r.commit("first")
	head := r.git("rev-parse", "HEAD")

	// An expired token: the site serves the logged-out calendar.
	writeTestFile(t, filepath.Join(r.dir, ".AOC_TOKEN"), "expired\n", 0600)
	writeTestFile(t, filepath.Join(r.dir, "notes.txt"), "change\n", 0644)
	r.git("add", "-A")

	cmd := exec.Command("git", "commit", "-q", "-m", "should fail")
	cmd.Dir = r.dir
	cmd.Env = r.env
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("commit should have been aborted:\n%s", out)
	}
	for _, want := range []string{"session token may have expired", "commit was aborted", "git commit --no-verify"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("output does not contain %q:\n%s", want, out)
		}
	}
	if got := r.git("rev-parse", "HEAD"); got != head {
		t.Error("a commit was made even though the hook failed")
	}
	if got := readFile(t, filepath.Join(r.dir, "2024", "day01", "completed")); got != "1" {
		t.Errorf("completed = %q, the failed refresh should leave it at 1", got)
	}
}

func TestReadmeQuietAndHelp(t *testing.T) {
	r := newHookRepo(t)

	if out := r.run("bash", "./aoc-readme.sh", "--quiet"); out != "" {
		t.Errorf("--quiet should print nothing, got:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(r.dir, "README.md")); err != nil {
		t.Errorf("--quiet should still write README.md: %v", err)
	}

	if out := r.run("bash", "./aoc-readme.sh", "--help"); !strings.Contains(out, "Usage:") {
		t.Errorf("--help should print usage, got:\n%s", out)
	}
}
