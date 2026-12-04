// SPDX-License-Identifier: MIT

package gitinfo

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// TestAdded dates a heading from the commit that added it as it is now: a
// heading that was added, removed and added again dates from the last
// addition, and one that is back but not committed has no date.
func TestAdded(t *testing.T) {
	requireGit(t)
	top := t.TempDir()
	// The checked directory is a nested module, as in a CLI under cmd/.
	dir := filepath.Join(top, "cmd", "tool")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	git := func(date string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = top
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t",
			"GIT_COMMITTER_EMAIL=t@example.com", "GIT_AUTHOR_DATE="+date, "GIT_COMMITTER_DATE="+date)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	write := func(body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "RELEASE.md"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	commit := func(date, msg string) {
		t.Helper()
		git(date, "add", ".")
		git(date, "commit", "-qm", msg)
	}
	const head = "## v1.1.0"
	git("2026-01-01T00:00:00Z", "init", "-q")
	write("# Releases\n\n## v1.0.0\n\n- First.\n")
	commit("2026-01-01T00:00:00Z", "v1.0.0")
	r := Open(dir)
	if _, ok := r.Added("RELEASE.md", head); ok {
		t.Fatal("never added: no date")
	}

	write("# Releases\n\n## v1.1.0\n\n- Second.\n\n## v1.0.0\n\n- First.\n")
	commit("2026-01-02T00:00:00Z", "add v1.1.0")
	want := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	if at, ok := r.Added("RELEASE.md", head); !ok || !at.Equal(want) {
		t.Fatalf("added once: %v %v, want %v", at, ok, want)
	}

	// Folded away, then back without a commit.
	write("# Releases\n\n## v1.0.0\n\n- First.\n")
	commit("2026-01-03T00:00:00Z", "fold v1.1.0")
	write("# Releases\n\n## v1.1.0\n\n- Third.\n\n## v1.0.0\n\n- First.\n")
	if at, ok := r.Added("RELEASE.md", head); ok {
		t.Fatalf("back but not committed: %v, want no date", at)
	}

	commit("2026-01-09T00:00:00Z", "add v1.1.0 again")
	want = time.Date(2026, 1, 9, 0, 0, 0, 0, time.UTC)
	if at, ok := r.Added("RELEASE.md", head); !ok || !at.Equal(want) {
		t.Fatalf("added again: %v %v, want %v (the last addition, not the first)", at, ok, want)
	}

	// An edit that keeps the heading does not move its date.
	write("# Releases\n\n## v1.1.0\n\n- Third, reworded.\n\n## v1.0.0\n\n- First.\n")
	commit("2026-01-10T00:00:00Z", "reword")
	if at, ok := r.Added("RELEASE.md", head); !ok || !at.Equal(want) {
		t.Fatalf("after an edit: %v %v, want %v", at, ok, want)
	}
}

// TestLastLine dates the last commit that added or removed a whole line.
func TestLastLine(t *testing.T) {
	requireGit(t)
	dir := t.TempDir()
	git := func(date string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t",
			"GIT_COMMITTER_EMAIL=t@example.com", "GIT_AUTHOR_DATE="+date, "GIT_COMMITTER_DATE="+date)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	const file, mark = "RELEASE.md", "**Status:** draft"
	if _, _, ok := Open(dir).LastLine(file, mark); ok {
		t.Fatal("no repository: no date")
	}
	git("2026-01-01T00:00:00Z", "init", "-q")
	r := &Repo{Dir: dir}
	day := func(n int) time.Time { return time.Date(2026, 1, n, 0, 0, 0, 0, time.UTC) }
	for _, st := range []struct {
		day     int
		body    string // "" removes the file
		present bool
		at      int // 0: no such commit
	}{
		{1, "## v1.1.0\n\n- A line `" + mark + "` marks a draft.\n", false, 0},
		{2, "## v1.1.0\n\n" + mark + "  \n\n- A.\n", true, 2},
		{3, "## v1.1.0\n\n" + mark + "\n\n- A, reworded.\n", true, 3},
		{4, "## v1.1.0\n\n" + mark + "\n\n- B.\n", true, 3},
		{5, "## v1.1.0\n\n- B.\n", false, 5},
		{6, "## v1.1.0\n\n- C.\n", false, 5},
		{7, "## v1.1.0\n\n" + mark + "\n\n- C.\n", true, 7},
		{8, "", false, 8},
	} {
		p := filepath.Join(dir, file)
		if st.body == "" {
			if err := os.Remove(p); err != nil {
				t.Fatal(err)
			}
		} else if err := os.WriteFile(p, []byte(st.body), 0o600); err != nil {
			t.Fatal(err)
		}
		date := day(st.day).Format(time.RFC3339)
		git(date, "add", "-A")
		git(date, "commit", "-qm", "day")
		present, at, ok := r.LastLine(file, mark)
		if ok != (st.at > 0) || present != st.present || ok && !at.Equal(day(st.at)) {
			t.Errorf("day %d: %v %v %v, want %v, day %d", st.day, present, at, ok, st.present, st.at)
		}
	}
	if _, _, ok := (*Repo)(nil).LastLine(file, mark); ok {
		t.Error("no repository: no date")
	}
	if _, _, ok := (&Repo{Dir: t.TempDir()}).LastLine(file, mark); ok {
		t.Error("git fails: no date")
	}
}

// requireGit skips a test that needs git when git is not on PATH, and fails it
// instead when DOCSYNC_REQUIRE_GIT=1, so a CI job can make the prerequisite
// mandatory (TEST-007).
func requireGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		if os.Getenv("DOCSYNC_REQUIRE_GIT") == "1" {
			t.Fatalf("DOCSYNC_REQUIRE_GIT=1 but git is not on PATH: %v", err)
		}
		t.Skip("no git (set DOCSYNC_REQUIRE_GIT=1 to fail instead)")
	}
}
