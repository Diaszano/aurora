# Documentation

## User guides and references

- [README](../README.md) ([Português do Brasil](../README.pt-BR.md)) — overview, configuration, plan templates, installation, and limits.
- [Configuration JSON Schema](../config.schema.json) — schema for `config.json` and `config.jsonc` editor validation and documentation.
- [Migrating from orq](migration-from-orq.md) — steps for upgrading from `orq` (≤ 0.5.0) to `aurora`.
- [Contributing](../CONTRIBUTING.md) — local setup, coding standards, layout rationale, and PR rules.

## Architecture and layout

| Path | Responsibility |
|---|---|
| `embed.go` | Root package embedding `plugin/skills/aurora/SKILL.md`, `plugin/agents/*.md`, `templates/*.jsonc`, `config.schema.json`, and `plugin/.claude-plugin/plugin.json` (version). |
| `cmd/aurora` | CLI entrypoint handling `hook`, `template`, `--help`, `--version`, stdio, and exit codes. |
| `internal/team` | Config file lookup, JSONC stripping, validation, preset resolution, embedded templates, and agent frontmatter rewriting. |
| `internal/hook` | Hook handler for `SessionStart`, `UserPromptExpansion`, and `PreToolUse` edit guard plus session state cache. |
| `internal/launch` | CLI argument parsing, `claude` binary lookup, and Unix `syscall.Exec` handoff. |
| `plugin/` | Claude Code plugin manifest, specialist agent definitions, `/aurora` skill, and hook wiring. |
| `templates/` | Embedded JSONC configuration templates for `pro`, `max`, and `ultra` plans. |

## Historical specs and plans

- `superpowers/specs/` — architecture design specs. In [`2027-01-01-aurora-design.md`](superpowers/specs/2027-01-01-aurora-design.md), PR 1 (renaming `orq` to `aurora`) has shipped; PR 2 (`deepwork` workflow) and PR 3 (external memory and skills) remain future design specs.
- `superpowers/plans/` — historical implementation plans written in Portuguese.
