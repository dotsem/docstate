# specstate

`specstate` lists the numbered design docs (specs) of a repository with their status, and lints their structure. It is read-only, a single static binary, and prints either a table for people or JSON for scripts and AI agents.

It reads the specs where they already are. Status is free text, so each repository keeps its own vocabulary (`draft`, `approved`, `done (#42)`). Two header formats are supported and can be mixed in one directory.

An `adrstate` command for architecture decision records is planned in the same module (see [ROADMAP.md](ROADMAP.md)).

## Install

Requires Go 1.27.1 or newer:

```sh
go install github.com/dotsem/specstate/cmd/specstate@latest
```

Prebuilt archives for Linux, macOS and Windows (amd64, arm64) are built by GoReleaser and attached to each GitHub release, with a `checksums.txt`.

## Usage

```sh
specstate                  # table: status, number, title
specstate --json           # JSON array, for scripts and agents
specstate -s draft         # only specs whose status starts with "draft"
specstate lint             # structural checks, exit 1 on problems
specstate --version
```

Example:

```text
$ specstate
done (#9)  0004  Registration platform
draft        0007  Load testing with k6
```

| Flag                 | Meaning                                                                  |
| :------------------- | :----------------------------------------------------------------------- |
| `-s`, `--status` | Only specs whose status starts with the value, case-insensitive.         |
| `--json`           | Print JSON instead of a table.                                           |
| `--dir`            | Spec directory, instead of searching upwards from the working directory. |
| `--version`        | Print the version and exit.                                              |

`lint` takes `--dir` and ignores `--status` and `--json`.

### JSON

An array of objects. `status` is always present and is `""` when the spec has none. The four list fields hold strings and are omitted when empty.

| Field             | Type   | Source                                                  |
| :---------------- | :----- | :------------------------------------------------------ |
| `number`        | string | file name, kept literally (`0004` and `004` differ) |
| `slug`          | string | file name                                               |
| `title`         | string | the `# NNNN: Title` heading                           |
| `status`        | string | `status` in frontmatter, or the `Status:` line      |
| `pr`            | list   | frontmatter `pr`                                      |
| `depends`       | list   | frontmatter `depends`                                 |
| `supersedes`    | list   | frontmatter `supersedes`, or the `Supersedes:` line |
| `superseded_by` | list   | frontmatter `superseded_by`                           |

The output does not include the directory. A spec is the file `<spec directory>/<number>-<slug>.md`.

### Exit codes

| Code | Meaning                                                          |
| :--- | :--------------------------------------------------------------- |
| 0    | Success, or lint found nothing.                                  |
| 1    | `lint` found problems, printed as `file: message`.           |
| 2    | Usage error or I/O failure, for example no spec directory found. |

### Lint checks

- `missing Status`
- malformed frontmatter (no closing `---`, invalid YAML)
- `duplicate number`, reported on the later file
- a `Depends`, `Supersedes` or `SupersededBy` number that has no spec
- a `.md` file in the spec directory whose name is not `NNN[NN]-slug.md`

Lint never judges the value of a status.

## Finding the spec directory

`specstate` walks up from the working directory and uses the first of these it finds, in this order. `--dir` skips the search.

1. `docs/specs`
2. `specs`
3. `documents/specs`
4. `doc/specs`
5. `docs/spec`
6. `doc/spec`
7. `documents/spec`
8. `spec`

A bare `specs` or `spec` only counts when it holds a numbered spec file, so an unrelated folder of that name is skipped.

## Spec file formats

File names are `NNN[NN]-slug.md`: three to five digits, then a slug. Numbers are compared as literal strings and sorted numerically. Only the header, everything before the first `## ` heading, is read.

Each file picks its own format, so a repository can migrate gradually.

Frontmatter format:

```markdown
---
status: draft
pr: []
depends: []
supersedes: []
superseded_by: []
---

# 0007: Load testing with k6
```

Older line format:

```markdown
# 0007: Load testing with k6

Status: draft
Supersedes: 0003
```

A file that starts with `---` is read as frontmatter only. A malformed block is a lint problem; it is never retried as the line format.

## Not covered

- It does not create, edit or move specs.
- It does not validate status values or enforce a workflow.
- One spec per directory (`0001-name/README.md`) is not read.

## Development

Prerequisites: Go 1.27.1, [golangci-lint](https://golangci-lint.run) v2, [just](https://just.systems). [lefthook](https://lefthook.dev) is optional.

| Action | Command                                   |
| :----- | :---------------------------------------- |
| Run    | `just run`                              |
| Build  | `just build` (writes `bin/specstate`) |
| Format | `just fmt`                              |
| Lint   | `just lint`                             |
| Test   | `just test`                             |

`lefthook` runs format and then lint on staged `.go` files at pre-commit. CI runs the shared `dotactions/go` workflow on Linux, plus the tests on macOS and Windows. Pushing a `v*` tag runs the tests and then GoReleaser.

Layout: `cmd/specstate` is the entry point, `internal/cli` holds flags and exit codes, `internal/find` the only file I/O, `internal/spec` the parsing and lint, `internal/render` the output. Contributor rules are in [AGENTS.md](AGENTS.md).

## License

MIT, see [LICENSE](LICENSE).

## Recommended spec layout

This is the layout the tool is built around and the one new specs should use.

```text
docs/specs/
  0001-first-change.md
  0002-second-change.md
```

- One file per spec, named `NNNN-slug.md` with a four-digit number. Three and five digits also work, but pick one width per repository.
- One spec per pull request. A change that needs several PRs gets one spec per PR, with the overall sequence in `ROADMAP.md`.
- Metadata goes in the frontmatter, the heading is `# NNNN: Title`, and the body uses the same sections in every spec:

```markdown
---
status: draft
pr: []
depends: []
supersedes: []
superseded_by: []
---

# 0001: Title

## Why

## Scope

## Design

## Risks

## Plan

## Verification

## Assumptions
```

| Field             | Use                                                                                                                                                           |
| :---------------- | :------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `status`        | `draft` while being written, `approved` once the design is accepted, `done` after the implementing PR is audited and merged. The tool accepts any text. |
| `pr`            | Numbers of the implementing PRs, set when the spec is closed. Never a release version.                                                                        |
| `depends`       | Numbers of specs this one builds on.                                                                                                                          |
| `supersedes`    | Numbers of specs this one replaces. Add this spec's number to each old spec's `superseded_by`.                                                              |
| `superseded_by` | Numbers of specs that replace this one.                                                                                                                       |

List numbers exactly as they appear in the file names (`0010`, not `10`). A done spec is a record of what was decided; when the design changes, write a new spec that supersedes it instead of editing the old one.

My [spec skill](https://github.com/dotsem/dotfiles/blob/main/claude/.claude/skills/spec/SKILL.md) for Claude Code writes specs in exactly this layout. It is one personal setup, not a requirement: the tool only reads the files.

An agent skill that tells a coding agent how to use the command is in [skills/specstate](skills/specstate/SKILL.md). Copy it to `~/.claude/skills/specstate/` or a project's `.claude/skills/`.
