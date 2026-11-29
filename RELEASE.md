# docsync Releases

## v0.6.1

**Status:** draft
**Date:** 2026-11-29
**Previous release:** v0.6.0

### Fixed

- The day to tag finalized notes starts when they reach the main line, not with the commit on the branch of the release pull request: DS-REL follows first parents, and a `pull_request` run of GitHub Actions does not count what only the pull request has. A release pull request that was open for longer than a day failed its own check.

### Documentation

- README: the states draft, finalized and published, and how to move to them.

---

## v0.6.0

**Date:** 2026-11-29
**Previous release:** v0.5.0

### Added

- DS-REL knows a draft section: while a line `**Status:** draft` stands between the heading of the newest section and its notes, the section does not need a tag. A release that is under development for longer than a day needs no `ignore` entry, which switched the whole rule off for that version.
- The day to tag a section that was a draft starts with the commit that removes the line: the release pull request can finalize the notes without failing the check. Finalized notes that are not tagged within a day are reported as before.
- DS-REL reports a draft whose version is tagged, a draft that is not the newest section, and a Status line with another value.

### Changed

- The DS-REL finding for an untagged section names the draft mark as a way out.

---

## v0.5.0

**Date:** 2026-11-16
**Previous release:** v0.4.0

### Breaking

- An `exit_codes` directory that declares no `Exit…` integer constant, or a `json_types` directory with no `json` tag, is a DS-CONF finding (exit 1, subject `<cli> exit_codes` or `<cli> json_types`) instead of a check that is off. A CLI whose configured directory is mistyped or has moved, or whose exit codes are not integer literals (`iota`), now gets it. Fix the path, remove the key (DS-EXIT then checks the table only, as before), or accept the finding with an `ignore` entry for its subject.
- `--rules` with a rule docsync does not have (`docsync rules` lists them; case counts), or with no rule at all, exits 2 before it reads anything, instead of reporting nothing. A script or workflow that passes a misspelt rule now fails; correct the rule name.
- DS-CODE reports a Go block that imports a package `go list` cannot build, naming the package, at the block's first line; such a block used to pass unchecked. A block that imports `unsafe` is checked too; a cgo block is still skipped. A repository whose documents import a module it does not require, or whose dependencies cannot be fetched (offline, `GOPROXY=off`, a fork or Dependabot run without `OTFABRIC_READ_TOKEN`), can now get this finding and exit 1 where it got 0. Make the module require it, mark a block that is not meant to compile as `text`, or accept the finding with an `ignore` entry for DS-CODE and its subject (`API.md:12`).
- The generated marker counts only in `docs/api/`. A document elsewhere that starts with it is checked like any other document (in v0.4.0 only DS-GEN read it, and reported it as a package that is gone), and `docsync api` leaves it alone (v0.4.0 refused it with exit 10). A repository with such a document can now get findings for it; delete the marker line, or list the file in `exclude_docs`.
- A check whose tool cannot run (`go list` for DS-CODE, the manifest test of a configured CLI for DS-CMD, DS-FLAG and DS-EX) exits 10 instead of 1, and standard error names the rule (`docsync: DS-CODE could not run: …`); with `--rules` naming only such a rule, the run used to pass with nothing checked. An unexpected internal error exits 10, with its stack on standard error, instead of the Go runtime's 2. In `docs-check.yml`, enforce mode failed such a run already; warn mode, which passes exit 1, now fails it, and a script that tells 1 from 10 sees the change. An `ignore` entry for that DS-CONF finding (subject `typecheck` or `<cli> manifest`), or `--rules` without the rules it stops and without DS-CONF, lets the run go on without it.

### Fixed

- The scratch module of the type check keeps the `replace ( … )` blocks of the checked `go.mod` and its `replace` lines that end in a comment, and it is removed when `go list` fails, as it is when it succeeds. `go list std` runs in the checked directory, with the toolchain that module selects.

---

## v0.4.0

**Date:** 2026-11-15
**Previous release:** v0.3.2

### Breaking

- `docsync check` and `docsync api` read the checked directory only through a reader confined to it: regular files inside it, and a symbolic link only when it resolves inside it. A document, Go file, `go.mod`, `go.sum` or `.otfabric/docsync.json` that is a link leaving the directory (a link with an absolute target included), a named pipe, a device or a directory, a file over 64 MiB, and a run over 1 GiB of reads or 1,048,576 directory entries now stop the run with exit code 10 and a message that names the file. So does an `exit_codes` or `json_types` path that leaves the directory. A repository whose documents are symbolic links to files outside its tree now gets exit 10; replace such links with the files themselves.
- `docsync api` writes and removes only regular files in `docs/api/`, and `docs` and `docs/api` must be directories, not symbolic links. When a path fails this, it exits 10 and changes nothing; that includes a file outside `docs/api/` that starts with the generated marker, which it used to remove. Replace a linked `docs` or `docs/api` with the directory itself, and edit or delete such a marker file by hand.

### Added

- `docs/json-output.md` documents the JSON output: the fields, their order and what the output holds for each exit code.
- Fuzz targets for the Markdown, configuration, shell-word and Go-block parsers; CI runs each for 10 s (`make fuzz` locally).
- An end-to-end suite, `e2e/`: it builds the binary, with `-race` when the tests run with it, and runs it on the fixture modules and on trees the tests make.

### Changed

- The `github` format escapes the `file=` property as GitHub's workflow commands require (`%`, CR, LF, `:` and `,`). Every format but `json` shows control characters, the Unicode bidirectional controls and bytes that are not UTF-8 in file names and messages as `\xNN` or `\uNNNN`, so each finding is one line; the messages on standard error do the same.
- README: the commands pin v0.4.0, and "In CI" describes how the organisation runs docsync now. `docs/exitcodes.md` gives `docsync api` without `go.mod` (exit 3) and a refused file (exit 10) their place.
- SECURITY.md: what docsync reads, what `docsync api` writes, and the limits of both.

### Security

- Reads of the checked directory and the writes of `docsync api` are confined to that directory and bounded in size (SECURITY.md).

---

## v0.3.2

**Date:** 2026-11-14
**Previous release:** v0.3.1

### Fixed

- DS-REL dates an untagged newest section from the last commit that added its heading, not the first. A heading that was added, folded into another section and written again (go-iec61850's `## v1.21.0`) is no longer reported as days old in the pull request that writes it again. A heading that is back in the work tree but not committed has no date, as one never committed has none.

---

## v0.3.1

**Date:** 2026-11-07
**Previous release:** v0.3.0

### Fixed

- DS-SEC accepts a "Latest release" supported-versions row that names the version in parentheses (`Latest release (v1.4.x)`); the version must be the latest minor, as a bare `v1.4.x` must.
- A build-ignored `_test.go` file (`//go:build ignore`) is skipped like a build-ignored non-test file: its test functions no longer count for DS-REF and its imports are no longer recorded.
- The `goapi.ExportedNames` doc comment no longer claims struct fields; it returns funcs, values, types and the methods of exported types.

---

## v0.3.0

**Date:** 2026-11-07
**Previous release:** v0.2.0

### Added

- DS-SEC reports a `SECURITY.md` without a supported-versions table.
- DS-EXIT knows exit code 13 (safety: a state-changing operation on a live, non-virtual target without the confirmation it requires); 9 is permission only.

### Changed

- DS-REF checks `ErrX` in inline code and `go` blocks, and `pkg.ErrX` of a module package in prose; an unqualified ErrX in prose or a table (IEC 61850 ErrTerm, ErrPar) is no longer reported.
- DS-REF accepts the test functions of `_test.go` files (`Test…`, `Fuzz…`, `Benchmark…`, `Example…`, including a package-level `Example`), qualified (`devicefile.FuzzParse`) or not.
- DS-REF accepts `pkg.Name` of a dependency package the module imports under a name a local package also has (go-ocpp's `client.HandshakeError` in ocppctl, which has `cmd/client`), looked up with `go list`.
- DS-VER treats a dependency version as a requirement only when the keyword stands right before the module's name ("requires go-x v1.2.3") or the version ends in `+`; "Fixed in go-x v1.0.1" in a line that also says "requires" is not a claim. A Markdown link whose text is the module (otfabric/go-x) counts as its name, as in "built on otfabric/go-x v1.2.3" written as a link.
- DS-JSON accepts a field named as a segment of a path: `attempts[].offered`, `meta.id`, `a[].b[].c`.
- `HANDOFF-*.md` (design hand-off notes) are excluded by default.
- DS-SEC accepts a supported-versions cell that starts with the version and adds a note (`0.8.x (latest: v0.8.2)`).
- DS-SEC accepts an open-ended supported-versions row (`0.6.6 and later`, `0.6+`, `>= 0.6`) that includes the latest release tag.

### Fixed

- DS-CODE: a package name several module packages share resolves to the one declaring the selected names, and to a public package before an `internal/` one, instead of the shortest import path; when none declares them, to the dependency package of that name the module imports.
- DS-FLAG: a root flag's command is named without a trailing space.
- The library fixture no longer depends on docsync's own release tags.

---

## v0.2.0

**Date:** 2026-11-07
**Previous release:** v0.1.0

### Added

- `docsync api`: the API reference of the public packages in `docs/api/`, one file per package and an index, from the declarations and doc comments; platform-specific declarations of linux, darwin, windows and freebsd once each.
- DS-GEN: the generated reference is current. The generated files count for DS-API and are read by no other check.

### Changed

- DS-REL reports a section that copies most of the previous one (three or more bullets, more than half) instead of every repeated bullet: status lines such as "None." or "opcua-interop v0.13.0 (unchanged)" repeat.
- DS-SEC accepts a "Latest release" row in the supported-versions table.
- DS-EXIT accepts the usual synonyms of the organisation's meanings, in the table and in the constant names (`ExitConnection` is transport, "refused" is protocol, "not supported" is unsupported).
- `skip_dirs` leaves out `test/**` and `tests/**` by default.

### Fixed

- DS-CODE: `errors.New` (and any standard package) in a module that has a package of the same name resolves to the standard library when the module's package lacks the member.
- DS-CODE: a `var ( ErrX // … )` block that only lists names is checked for the names instead of failing to parse.

---

## v0.1.0

**Date:** 2026-11-07

### Added

- `docsync check`: the rules DS-API, DS-REF, DS-ERR, DS-CODE, DS-SIG, DS-VER, DS-SEC and DS-REL for Go modules, and DS-CMD, DS-FLAG, DS-EX, DS-EXIT and DS-JSON for cobra CLIs, with `--format text|github|json|markdown` and `--rules`.
- `docsync template`: the `TestDocsyncManifest` test a cobra CLI carries (manifest version 1).
- `.otfabric/docsync.json`: API documents, excluded documents, skipped package directories, CLIs, and accepted findings with their reasons.

---
