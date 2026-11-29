// SPDX-License-Identifier: MIT

// Package gitinfo reads the release tags and history docsync needs from git.
package gitinfo

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Repo is a git work tree. A nil *Repo has no tags and no history: the
// checks that need git are then skipped.
type Repo struct {
	Dir  string
	tags []Version
}

// Open returns the repository holding dir, or nil when dir is not in a git
// work tree or git is not installed.
func Open(dir string) *Repo {
	out, err := exec.Command("git", "-C", dir, "rev-parse", "--is-inside-work-tree").Output()
	if err != nil || strings.TrimSpace(string(out)) != "true" {
		return nil
	}
	r := &Repo{Dir: dir}
	out, err = exec.Command("git", "-C", dir, "tag", "-l", "v*").Output()
	if err == nil {
		for _, t := range strings.Fields(string(out)) {
			if v, ok := Parse(t); ok {
				r.tags = append(r.tags, v)
			}
		}
	}
	slices.SortFunc(r.tags, Version.Compare)
	return r
}

// Tags returns the release tags vX.Y.Z, oldest first.
func (r *Repo) Tags() []Version {
	if r == nil {
		return nil
	}
	return r.tags
}

// Latest returns the newest release tag.
func (r *Repo) Latest() (Version, bool) {
	t := r.Tags()
	if len(t) == 0 {
		return Version{}, false
	}
	return t[len(t)-1], true
}

// HasTag reports whether v is tagged.
func (r *Repo) HasTag(v Version) bool { return slices.Contains(r.Tags(), v) }

// Added returns the time of the commit that added s to file as it is now:
// the newest commit that changed how often s occurs in file, when file holds
// s at that commit. A string that was added, removed and added again dates
// from the last addition. file is relative to the repository's directory.
// Added returns false when no commit added s, or when the newest such commit
// removed it (s is back in the work tree but not committed yet), and for a
// change that is in a pull request only (see last).
func (r *Repo) Added(file, s string) (time.Time, bool) {
	if r == nil {
		return time.Time{}, false
	}
	commit, at, ok := r.last("-S"+s, file)
	if !ok {
		return time.Time{}, false
	}
	// "./" makes the path relative to r.Dir, not to the top of the work tree.
	blob, err := exec.Command("git", "-C", r.Dir, "show", commit+":./"+file).Output()
	if err != nil || at.IsZero() || !strings.Contains(string(blob), s) {
		return time.Time{}, false
	}
	return at, true
}

// LastLine returns the date of the last commit that added or removed line
// (a whole line, ignoring white space at its end) in file, and whether file
// had it after that commit. The date is zero for a change that is in a pull
// request only (see last). It returns false when there is no such commit.
func (r *Repo) LastLine(file, line string) (present bool, at time.Time, ok bool) {
	if r == nil {
		return false, time.Time{}, false
	}
	commit, at, ok := r.last("-G^"+regexp.QuoteMeta(line)+"[[:space:]]*$", file)
	if !ok {
		return false, time.Time{}, false
	}
	// No blob: the commit removed the file.
	blob, _ := exec.Command("git", "-C", r.Dir, "show", commit+":./"+file).Output()
	for _, l := range strings.Split(string(blob), "\n") {
		if strings.TrimRight(l, " \t\r") == line {
			return true, at, true
		}
	}
	return false, at, true
}

// last returns the newest commit that the pickaxe option pick finds for file,
// and its date. It follows first parents: what a merged branch changed dates
// from the merge, when it reached the main line, not from the commits of the
// branch. The date is zero when that commit is the merge of a pull request
// that GitHub checks before it is merged. It returns false when there is no
// such commit.
func (r *Repo) last(pick, file string) (string, time.Time, bool) {
	out, err := exec.Command("git", "-C", r.Dir, "log", "-1", "--format=%H %ct", "--first-parent", "--diff-merges=first-parent", pick, "--", file).Output()
	var commit string
	var sec int64
	if err == nil {
		_, err = fmt.Sscan(string(out), &commit, &sec) // EOF when there is no commit
	}
	if err != nil {
		return "", time.Time{}, false
	}
	if commit == r.pullRequest() {
		return commit, time.Time{}, true
	}
	return commit, time.Unix(sec, 0), true
}

// pullRequest returns the commit a pull_request run of GitHub Actions checks,
// the merge of the pull request into its base that is not on the base yet, or
// "" for any other HEAD.
func (r *Repo) pullRequest() string {
	if os.Getenv("GITHUB_EVENT_NAME") != "pull_request" {
		return ""
	}
	out, err := exec.Command("git", "-C", r.Dir, "rev-list", "--parents", "-n", "1", "HEAD").Output()
	if f := strings.Fields(string(out)); err == nil && len(f) == 3 {
		return f[0]
	}
	return ""
}

// Version is a release version X.Y.Z.
type Version struct{ Major, Minor, Patch int }

var versionRE = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)$`)

// Parse reads vX.Y.Z (the v is optional). Pre-releases are not versions.
func Parse(s string) (Version, bool) {
	m := versionRE.FindStringSubmatch(s)
	if m == nil {
		return Version{}, false
	}
	a, _ := strconv.Atoi(m[1])
	b, _ := strconv.Atoi(m[2])
	c, _ := strconv.Atoi(m[3])
	return Version{a, b, c}, true
}

// Compare orders versions.
func (v Version) Compare(w Version) int {
	switch {
	case v.Major != w.Major:
		return v.Major - w.Major
	case v.Minor != w.Minor:
		return v.Minor - w.Minor
	default:
		return v.Patch - w.Patch
	}
}

func (v Version) String() string {
	return "v" + strconv.Itoa(v.Major) + "." + strconv.Itoa(v.Minor) + "." + strconv.Itoa(v.Patch)
}
