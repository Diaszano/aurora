# Contributing to aurora

## Prerequisites

- Go 1.27 or newer
- macOS or Linux
- [mise](https://mise.jdx.dev/) (manages the pinned toolchain and tasks)

Set up the toolchain and Git hooks once per clone:

```bash
mise install
mise run hooks
```

## Development tasks

```bash
mise run ci               # everything CI runs (format, lint, build, coverage, hygiene, vuln)
mise run fmt              # format Go files with vxc (gci, gofumpt, golines)
mise run lint             # go vet, go mod tidy -diff, vxc lint, git rules tests
mise run test             # race tests for packages changed since origin/main
mise run coverage         # race tests for all packages with 80% minimum coverage
mise run hygiene          # file and security checks from hk.pkl over the repo
mise run vuln             # govulncheck vulnerability scan
mise run snapshot         # local GoReleaser dry run into dist/ (nothing is published)
mise run plugin-validate  # validates plugin manifests (requires Claude Code)
```

## Repository layout

`embed.go` lives at the module root because Go's `//go:embed` directive cannot traverse parent directories (`..`). Placing the embed package at the root lets it embed `plugin/`, `templates/`, and `config.schema.json` directly for `cmd/aurora` and `internal/` packages without duplicating files.

## Coding standards

Quality checks are defined in `vxc.yml` and `hk.pkl`:

- Formatting: `gofumpt`, `golines` (100-column max line length), and `gci` import sections in order: `standard`, `default`, `blank`, `dot`, `localmodule`.
- Comments: every exported symbol requires a Go doc comment starting with the symbol name. Avoid comments inside function bodies or on unexported helpers.
- Tests: run with `-race`; `scripts/coverage.sh` enforces at least 80% total statement coverage.
- Hygiene: LF line endings only, single trailing newline, no UTF-8 BOM, and zero trailing whitespace in non-Markdown files. `LICENSE`, `CHANGELOG.md`, `README.pt-BR.md`, and `docs/` are excluded from `typos`.

## Branches, commits, and documentation

- Branch names must match `<type>/<kebab-case>` (for example, `feat/brew-mise-distribution` or `fix/guard-symlink`).
- Commit messages and PR titles must follow Conventional Commits (`<type>(optional-scope): <subject>`), lowercase type, at most 100 characters, with a blank line before any body.
- Do not add AI attribution trailers.
- Keep code, comments, commit messages, PR descriptions, and `README.md` in English. When changing user-facing documentation in `README.md`, update `README.pt-BR.md` in the same PR.
