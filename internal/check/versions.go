// SPDX-License-Identifier: MIT

package check

import (
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/otfabric/docsync/internal/finding"
	"github.com/otfabric/docsync/internal/gitinfo"
	"github.com/otfabric/docsync/internal/markdown"
)

var (
	// "Requires Go 1.26 or later", "Go 1.26+", "needs Go 1.26.3".
	goClaimRE = regexp.MustCompile(`(?i)(?:\b(?:requires?|needs?|minimum|built with|build with)\b[^.\n]{0,20}?\bGo\s+(\d+\.\d+(?:\.\d+)?)\b|\bGo\s+(\d+\.\d+(?:\.\d+)?)(?:\s*\+|\s+or\s+(?:later|newer|above)|\s+and\s+later))`)
	depKeyRE  = regexp.MustCompile(`(?i)\b(built on|built with|requires?|needs?|depends on|based on|uses|pinned to)\b|v\d+\.\d+\.\d+\+`)
	// depNearRE is a requirement keyword right before the module name:
	// "requires go-x", "built on `go-x`", "depends on the go-x module".
	depNearRE = regexp.MustCompile(`(?i)\b(?:built on|built with|requires?|needs?|depends on|based on|uses|pinned to)\s+(?:(?:the|at least|module|library)\s+)*[` + "`" + `*\[]*(?:github\.com/)?(?:otfabric/)?$`)
	linkRE    = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	semverRE  = regexp.MustCompile(`\bv(\d+\.\d+\.\d+)\b`)
)

// Versions checks the Go and OT Fabric dependency versions the documents
// state against go.mod (DS-VER).
func Versions(r *Repo) []finding.Finding {
	if r.Module == nil {
		return nil
	}
	var out []finding.Finding
	goVer := normGo(r.Module.GoVersion)
	deps := map[string]string{} // repository name -> version
	for p, v := range r.Module.Requires {
		if strings.HasPrefix(p, "github.com/otfabric/") {
			deps[path.Base(strings.TrimSuffix(p, "/v"+strings.TrimPrefix(semverMajor(v), "v")))] = v
		}
	}
	for _, d := range r.Docs {
		for i, l := range d.Lines {
			if d.InBlock(i + 1) {
				continue
			}
			if goVer != "" {
				for _, m := range goClaimRE.FindAllStringSubmatch(l, -1) {
					v := m[1] + m[2]
					if normGo(v) != goVer && v != r.Module.Toolchain {
						out = append(out, finding.Finding{Rule: "DS-VER", File: d.Path, Line: i + 1, Subject: "go " + v,
							Message: fmt.Sprintf("states Go %s; go.mod says go %s", v, r.Module.GoVersion)})
					}
				}
			}
			if !depKeyRE.MatchString(l) {
				continue
			}
			l := linkRE.ReplaceAllString(l, "$1") // "built on [otfabric/go-x](https://…) v1.2.3"
			for name, want := range deps {
				idx := strings.Index(l, name)
				for idx >= 0 {
					end := idx + len(name)
					if (idx == 0 || !isNameChar(l[idx-1])) && (end == len(l) || !isNameChar(l[end])) {
						rest := l[end:min(len(l), end+40)]
						mm := semverRE.FindStringSubmatchIndex(rest)
						// A claim: the keyword attached to the name, or "go-x v1.2.3+"
						// (not "fixed in go-x v1.2.3", nor "requires" elsewhere on the line).
						claim := mm != nil && (depNearRE.MatchString(l[max(0, idx-40):idx]) || mm[1] < len(rest) && rest[mm[1]] == '+')
						if claim && !strings.Contains(rest[:mm[0]], "go-") {
							got := "v" + rest[mm[2]:mm[3]]
							if got != want {
								out = append(out, finding.Finding{Rule: "DS-VER", File: d.Path, Line: i + 1, Subject: name + " " + got,
									Message: fmt.Sprintf("states %s %s; go.mod requires %s", name, got, want)})
							}
						}
					}
					n := strings.Index(l[end:], name)
					if n < 0 {
						break
					}
					idx = end + n
				}
			}
		}
	}
	return out
}

func isNameChar(c byte) bool {
	return c == '-' || c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

func semverMajor(v string) string {
	if i := strings.IndexByte(v, '.'); i > 0 {
		return v[:i]
	}
	return v
}

// normGo turns 1.26 and 1.26.0 into the same string.
func normGo(v string) string {
	if strings.Count(v, ".") == 1 {
		return v + ".0"
	}
	return v
}

var (
	emailRE     = regexp.MustCompile(`[A-Za-z0-9._%+-]+@otfabric\.[a-z]+`)
	supportedRE = regexp.MustCompile(`(?i)^v?(\d+)\.(\d+)\.x(?:$|[\s(,;:])`)
	latestRE    = regexp.MustCompile(`(?i)^(?:the )?(?:latest|current|newest|most recent)(?: (?:release|version|minor))?(?:\s*\(([^()]*)\))?$`)
	yesRE       = regexp.MustCompile(`^(?:(?i:yes|supported)\b|✓|✅|✔|:white_check_mark:)`)
)

// "0.6.6 and later", "0.6+", ">= 0.6", "v1.2.x or newer".
var (
	openEndRE   = regexp.MustCompile(`(?i)^v?(\d+)\.(\d+)(?:\.(\d+))?(?:\.x)?\s*(?:\+|(?:and|or)\s+(?:later|newer|above|up)|onwards)(?:$|[\s(,;:])`)
	openStartRE = regexp.MustCompile(`(?i)^(?:>=|≥)\s*v?(\d+)\.(\d+)(?:\.(\d+))?(?:\.x)?(?:$|[\s(,;:])`)
)

// openEnded reports whether ver is an open-ended range ("0.6.6 and later")
// that includes latest.
func openEnded(ver string, latest gitinfo.Version) bool {
	m := openEndRE.FindStringSubmatch(ver)
	if m == nil {
		m = openStartRE.FindStringSubmatch(ver)
	}
	if m == nil {
		return false
	}
	var from gitinfo.Version
	from.Major, _ = strconv.Atoi(m[1])
	from.Minor, _ = strconv.Atoi(m[2])
	from.Patch, _ = strconv.Atoi(m[3]) // "" is 0
	return latest.Compare(from) >= 0
}

var versionHeadRE = regexp.MustCompile(`(?i)^versions?$`)

// cellText is a table cell without emphasis and code marks.
func cellText(c string) string {
	return strings.TrimSpace(strings.NewReplacer("`", "", "*", "", "_", "").Replace(c))
}

// supportsMinor reports whether ver starts with the minor want ("0.8.x").
func supportsMinor(ver, want string) bool {
	m := supportedRE.FindStringSubmatch(ver)
	return m != nil && m[1]+"."+m[2]+".x" == want
}

// latestRow reports whether ver is a "Latest release" cell: bare, it names
// the latest minor, whatever it is; with a parenthesised version ("Latest
// release (v1.4.x)") that version must be the latest minor, as a bare
// "v1.4.x" must.
func latestRow(ver, want string) bool {
	m := latestRE.FindStringSubmatch(ver)
	if m == nil {
		return false
	}
	return !strings.Contains(ver, "(") || supportsMinor(strings.TrimSpace(m[1]), want)
}

// SecurityAddress is the only address for private security reports.
const SecurityAddress = "security@otfabric.io"

// Security checks the security contact and the supported versions table
// (DS-SEC).
func Security(r *Repo) []finding.Finding {
	var out []finding.Finding
	for _, d := range r.Docs {
		for i, l := range d.Lines {
			for _, e := range emailRE.FindAllString(l, -1) {
				if strings.HasSuffix(e, "@otfabric.io") {
					continue
				}
				out = append(out, finding.Finding{Rule: "DS-SEC", File: d.Path, Line: i + 1, Subject: e,
					Message: fmt.Sprintf("%s: OT Fabric addresses are @otfabric.io (security reports: %s)", e, SecurityAddress)})
			}
		}
	}
	d := r.ReadDoc("SECURITY.md")
	if d == nil {
		return out
	}
	if !strings.Contains(d.Text(), SecurityAddress) {
		out = append(out, finding.Finding{Rule: "DS-SEC", File: d.Path, Line: 1, Subject: "contact",
			Message: "SECURITY.md does not name " + SecurityAddress})
	}
	var tables [][]markdown.Row
	for _, t := range d.Tables() {
		if len(t[0].Cells) >= 2 && versionHeadRE.MatchString(cellText(t[0].Cells[0])) {
			tables = append(tables, t)
		}
	}
	if len(tables) == 0 {
		return append(out, finding.Finding{Rule: "DS-SEC", File: d.Path, Line: 1, Subject: "supported versions",
			Message: "SECURITY.md has no supported-versions table (| Version | Supported |)"})
	}
	latest, ok := r.Git.Latest()
	if !ok {
		return out
	}
	want := fmt.Sprintf("%d.%d.x", latest.Major, latest.Minor)
	found := false
	for _, t := range tables {
		for _, row := range t[1:] {
			if len(row.Cells) < 2 {
				continue
			}
			ver := cellText(row.Cells[0]) // "0.8.x", "0.8.x (latest: v0.8.2)"
			if (supportsMinor(ver, want) || latestRow(ver, want) || openEnded(ver, latest)) && yesRE.MatchString(strings.TrimSpace(row.Cells[1])) {
				found = true
			}
		}
	}
	if !found {
		out = append(out, finding.Finding{Rule: "DS-SEC", File: d.Path, Line: tables[0][0].Line, Subject: "supported " + want,
			Message: fmt.Sprintf("the supported-versions table does not support %s (latest release %s)", want, latest)})
	}
	return out
}

var (
	releaseRE = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)
	bumpRE    = regexp.MustCompile(`(?i)^(built on|built with|bump|go-[a-z0-9-]+ v\d)`)
	statusRE  = regexp.MustCompile(`^\*\*Status:\*\*(.*)$`)
)

// Now is the clock of the release check (tests replace it).
var Now = time.Now

// draft is the status of a section under development, draftLine its line. A
// section without a Status line is finalized, and published once its version
// is tagged.
const (
	draft     = "draft"
	draftLine = "**Status:** " + draft
)

// Release checks RELEASE.md (DS-REL): a section that repeats most of the
// previous release's bullets word for word, a newest section that is still not
// tagged a day after it was committed or finalized, and a draft section that
// is tagged or not the newest.
//
// A section is a draft while a line "**Status:** draft" stands between its
// heading and its notes. A release under development stays a draft as long as
// it takes. Without the line it is finalized, and the day to tag it starts when
// the removal reaches the main line; a release pull request may take longer
// than that. Once it is tagged, it is published.
func Release(r *Repo) []finding.Finding {
	d := r.ReadDoc("RELEASE.md")
	if d == nil {
		return nil
	}
	type section struct {
		version string
		line    int
		bullets map[string]int
		status  string // of the Status line, "" without one
		sline   int    // its line
		head    bool   // reading the lines before the notes
	}
	var secs []*section
	var cur *section
	for i, l := range d.Lines {
		if d.InBlock(i + 1) {
			continue
		}
		if strings.HasPrefix(l, "## ") {
			v := strings.TrimSpace(l[3:])
			if f := strings.Fields(v); len(f) > 0 && releaseRE.MatchString(f[0]) {
				cur = &section{version: f[0], line: i + 1, bullets: map[string]int{}, head: true}
				secs = append(secs, cur)
				continue
			}
			cur = nil
		}
		if cur == nil {
			continue
		}
		if strings.HasPrefix(l, "- ") || strings.HasPrefix(l, "#") || strings.TrimSpace(l) == "---" {
			cur.head = false
		}
		if m := statusRE.FindStringSubmatch(l); m != nil && cur.head && cur.sline == 0 {
			cur.status, cur.sline = strings.TrimSpace(m[1]), i+1
		}
		if strings.HasPrefix(l, "- ") {
			b := strings.Join(strings.Fields(l[2:]), " ")
			if _, dup := cur.bullets[b]; !dup {
				cur.bullets[b] = i + 1
			}
		}
	}
	// A section that copies most of the previous one was pasted and not
	// rewritten. Single repeated bullets are status lines ("None.",
	// "opcua-interop v0.13.0 (unchanged).", the Go version) and stay.
	var out []finding.Finding
	for i := 0; i+1 < len(secs); i++ {
		newer, older := secs[i], secs[i+1]
		first, repeated, total := 0, 0, 0
		for b, line := range newer.bullets {
			if bumpRE.MatchString(b) {
				continue
			}
			total++
			if _, ok := older.bullets[b]; ok {
				repeated++
				if first == 0 || line < first {
					first = line
				}
			}
		}
		if repeated >= 3 && 2*repeated > total {
			out = append(out, finding.Finding{Rule: "DS-REL", File: d.Path, Line: first, Subject: newer.version,
				Message: fmt.Sprintf("%s repeats %d of its %d bullets from %s word for word", newer.version, repeated, total, older.version)})
		}
	}
	for i, sec := range secs {
		if sec.sline == 0 {
			continue
		}
		v, _ := gitinfo.Parse(sec.version)
		msg := ""
		switch {
		case sec.status != draft:
			msg = fmt.Sprintf("%s has status %q: the only status is %q, and a finalized section has no Status line", sec.version, sec.status, draft)
		case r.Git != nil && r.Git.HasTag(v):
			msg = fmt.Sprintf("%s is tagged but its notes are still marked as a draft: remove the Status line", sec.version)
		case i > 0:
			msg = fmt.Sprintf("%s is marked as a draft but is not the newest section: only the next release can be a draft", sec.version)
		default:
			continue
		}
		out = append(out, finding.Finding{Rule: "DS-REL", File: d.Path, Line: sec.sline, Subject: sec.version, Message: msg})
	}
	if len(secs) > 0 && r.Git != nil && len(r.Git.Tags()) > 0 {
		top := secs[0]
		v, _ := gitinfo.Parse(top.version)
		if !r.Git.HasTag(v) && top.status != draft {
			if at, ok := finalized(r.Git, d.Path, "## "+top.version); ok && Now().Sub(at) > 24*time.Hour {
				out = append(out, finding.Finding{Rule: "DS-REL", File: d.Path, Line: top.line, Subject: top.version,
					Message: fmt.Sprintf("%s has release notes since %s but is not tagged: release it, mark it as a draft (a line `**Status:** draft`) or fold the notes into the next release", top.version, at.UTC().Format(time.DateOnly))})
			}
		}
	}
	return out
}

// finalized returns when the notes under heading in file were committed, or
// when the newest draft mark of file was removed if that was later. It returns
// false when there is no such commit, or when the notes or the removal of the
// mark are not on the main line yet, but in the work tree or in a pull request
// that has not been merged.
func finalized(g *gitinfo.Repo, file, heading string) (time.Time, bool) {
	at, ok := g.Added(file, heading)
	if !ok {
		return time.Time{}, false
	}
	marked, changed, ok := g.LastLine(file, draftLine)
	if !ok {
		return at, true
	}
	if marked || changed.IsZero() {
		return time.Time{}, false
	}
	if changed.After(at) {
		return changed, true
	}
	return at, true
}
