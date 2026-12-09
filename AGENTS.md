# Agents Rules for specstate

Go CLI that lists and lints numbered design docs (`docs/specs/NNN[NN]-slug.md`) and shows which state each one is in. Binary `specstate`, module `github.com/dotsem/specstate`. An `adrstate` command is planned in the same module (see [ROADMAP.md](ROADMAP.md)); nothing is generalized for it before it exists.

## CRITICAL INSTRUCTIONS

1. **The Ponytail Workflow (Default Execution Mode)**:
    - Climb the senior dev ladder: YAGNI -> Reuse -> Stdlib -> Platform -> Deps -> Simplicity -> Minimal Diff.
    - Deletion over addition. Boring over clever. No abstraction for code with a single use.
    - Mark intentional simplifications with `// shortcut: <the limit>, <when to upgrade>`.
    - Non-trivial logic must leave behind at least one runnable check.

2. **Commit Policy**:
    - AI assistants are strictly prohibited from generating, suggesting, or running git commits, pushes, tags, or releases under any circumstance. Commits and releases are human-only.
    - Commit format: `action(scope): description` (e.g. `feat(find): support documents/specs`). Actions seen here: `feat`, `fix`, `refactor`, `chore`, `ci`, `docs`.

3. **Plan Execution Policy**:
    - **Never** proceed from a plan to code changes unless the human explicitly authorizes it ("go ahead", "approved", "execute").
    - A plan is for review. Keep your hands off the files until permission is given.

4. **Comments & Standards**:
    - A comment answers how, why, or "wtf?". Never restate what the code says. Short comments are lowercase.
    - Keep Go doc comments on every package and exported symbol.
    - `// TODO: <what>` only for functionality that is still missing.
    - Ceiling of 300 lines per file (tests included). Ask before a major split or refactor.
    - No dead code, no commented-out code, named constants over magic numbers.

## Layout

| Path | Responsibility |
| :--- | :--- |
| `cmd/specstate/main.go` | Entry point only: `os.Getwd`, `cli.Run`, `os.Exit` |
| `internal/cli` | Flags, subcommand dispatch, exit codes, `Version` (set via ldflags) |
| `internal/find` | The only file I/O: locate the spec directory, load and sort specs |
| `internal/spec` | Pure: `Parse` and the `formats` list, `Lint` (structural checks), `Spec` type |
| `internal/render` | Pure writers: table, JSON, lint problems |

`/pkg` stays empty until something is deliberately meant to be imported by other modules.

## Behavior contracts

- **Formats**: `# NNN[NN]: Title` plus either YAML frontmatter (`status`, `pr`, `depends`, `supersedes`, `superseded_by`) or `Status:` and optional `Supersedes:` lines. Each file picks its format: the first entry in `spec.formats` that claims it reads it (a leading `---` means frontmatter, anything else is the old lines). A format that claims a file owns its errors, so broken frontmatter is a lint problem and never falls back. A new format is one entry in `formats` and must claim strictly. Only the header, everything before the first `## `, holds the title and the old lines.
- **Status is free text.** Never validate its vocabulary: repos define their own (`draft`, `approved`, `done (#42)`). `--status` is a case-insensitive prefix match.
- **Numbers are literal strings** (`004` and `0004` differ); only sorting is numeric.
- **Directory lookup** walks up from the working directory over `find.layouts`, in priority order. A bare name (`specs`, `spec`) only counts if it holds a numbered spec, so unrelated folders don't match.
- **Exit codes**: `0` ok, `1` lint found problems, `2` usage error or I/O failure.
- **`lint` never judges status values.** It checks: missing `Status`, malformed frontmatter, duplicate number, dangling `Depends`/`Supersedes`/`SupersededBy`, misnamed `.md` files.
- A new flag, layout, format or lint check updates `--help`, the README, `skills/specstate/SKILL.md` and its tests in the same change.

## Go

- Code passes `gofmt` (via `golangci-lint fmt`) and `golangci-lint run` with the repo's `.golangci.yml`. Never bypass it, and never use `--no-verify`.
- Return early on errors and wrap them with context: `fmt.Errorf("load config: %w", err)`.
- Define interfaces at the consumer, only when a consumer needs one. No speculative interfaces.
- Pure logic goes in pure functions. Side effects sit at the edges (`find`, `cli`, `main`) and are passed in (`cwd`, `io.Writer`), so tests never need `os.Chdir`.
- Read files through `os.OpenRoot`, as `find.Load` does, so a symlink can't escape the spec directory.

## Testing

- Test first for new logic: write the test, run it, see it fail for the right reason, then implement. A bug fix starts with a failing regression test.
- `xxx_test.go` next to the target, subtests grouped with `t.Run`, assertions via `stretchr/testify` (`require` when a failure must stop the test).
- Use `t.TempDir()` for file fixtures. No mocks of the filesystem.
- Never edit a test to make it pass. If the test is wrong, stop and say why.
- Run only the tests you wrote or the ones affected (single package or `-run`). Run the full suite only when asked or before reporting a multi-package change as done.

## Commands

| Action | Command |
| :--- | :--- |
| Run | `just run` (`go run ./cmd/specstate/`) |
| Format | `just fmt` |
| Lint | `just lint` |
| Test | `just test` |

`lefthook` runs format then lint on staged `.go` files at pre-commit.

## CI & releases

- Workflows call the reusable workflows in `dotactions/go` (CI, release). Pin every `uses:` to the full 40-char SHA of a release tag with the version in a comment. Never `@main` or a floating tag.
- Releases are cut by the human pushing a `v*` tag. The shared release workflow runs the tests in a separate read-only job first, then GoReleaser. Never put tests in GoReleaser's `before.hooks`: they would run next to the write token.
- The version comes from `-X .../internal/cli.Version={{.Version}}` in `.goreleaser.yaml`. That flag contains the module path, so renaming the module means updating it.
- After editing a workflow, run `actionlint` (`docker run --rm -v "$PWD:/repo" -w /repo rhysd/actionlint:1.7.12`). Report honestly if it could not run.

## Specs for this repo

- Specs live in `docs/specs/NNNN-slug.md` and are written with the `spec` skill. A done spec is never edited to match later code: write a new one and mark the old one superseded.
- Plans and brainstorms never go in `docs/superpowers/`.
