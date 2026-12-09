---
name: specstate
description: List numbered design docs (docs/specs/NNN-slug.md) with their Status, or lint them, using the `specstate` CLI. Use when the user asks which specs exist, what state a spec is in, which specs are draft or approved, or wants the spec folder checked.
---
# specstate

`specstate` reads the header of every `NNN[NN]-slug.md` in the project's spec directory. It never writes. Two header formats are read, per file, so a repo can mix them:

- YAML frontmatter at the top: `status`, `pr`, `depends`, `supersedes`, `superseded_by`.
- Plain lines under the title: `Status: …` and an optional `Supersedes: NNNN`.

## List

```sh
specstate                # table: status, number, title
specstate --json         # for parsing
specstate -s draft       # only specs whose status starts with "draft" (case-insensitive prefix)
```

JSON is an array of `{"number", "slug", "title", "status", "pr", "depends", "supersedes", "superseded_by"}`. The four list fields are arrays of strings, omitted when empty. `status` is empty when the spec has none (the table shows `?`). The file is `<spec directory>/<number>-<slug>.md`; the output does not name the directory, so find it with `--dir` or the layouts below.

## Lint

```sh
specstate lint
```

- Exit `0`: clean, no output.
- Exit `1`: problems, one `file: message` per line (missing `Status`, malformed frontmatter, duplicate number, a `Depends`, `Supersedes` or `SupersededBy` number that has no spec, misnamed `.md`).
- Exit `2`: usage or I/O error, e.g. no spec directory found.

## Rules

- `Status:` is free text and each repo defines its own vocabulary (`draft`, `approved`, `done (#42)`). Never assume a value, list the statuses that exist first.
- Numbers are strings: `004` and `0004` are different specs.
- The directory is found by walking up from the working directory (`docs/specs`, `specs`, `documents/specs`, and a few more; a bare `specs` or `spec` only counts when it holds a numbered spec). `--dir <path>` overrides it.
- A file with frontmatter is read as frontmatter only: a `Status:` line in its body is ignored.
- `lint` ignores `--status` and `--json`.

## Not installed

If `specstate` is missing, tell the user it can be installed with `go install github.com/dotsem/specstate/cmd/specstate@latest` instead of installing it yourself, and read the header of each spec directly: the frontmatter block, or the `Status:` line under the title, before the first `## `.
