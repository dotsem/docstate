# Roadmap

Focus for now: specs only.

## Next

- Generated spec overview
  - `specs readme` writes the table between `<!-- specs:start -->` and `<!-- specs:end -->` markers in `docs/specs/README.md`.
  - `specs readme --check` regenerates and fails on a diff, wired into CI. Without it the committed file goes stale, so don't ship one without the other.
  - `find.Load` reports `README.md` as a misnamed file and `Lint` fails on it, so it needs an explicit skip.

## Later

- ADR support in new CLI (`adr ...`)
  - Reuse `find`, `Lint` and `render`. Pass the directory layouts and the header parser in as parameters.
  - Rename the `spec` package to something neutral first (e.g. `doc`).
  - Check how ADR headers look (MADR front matter, Nygard `## Status` heading) before generalizing `Parse`.
  - Decide the binary and module name before publishing: `specs` is awkward if it also handles ADRs.
  - ADRs get an optional date field. Specs don't (git has it).
- Spec date on the table, derived from git (`git log --diff-filter=A`), never typed by hand.
