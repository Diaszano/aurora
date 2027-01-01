# aurora

[Português do Brasil](README.pt-BR.md)

Orchestrator mode for Claude Code: one model plans and delegates to a team of specialists.

```bash
aurora                                                 # the team of the default preset, or the one from the config
aurora --preset cheap                                  # another built-in preset
aurora --oracle fable --executor claude-sonnet-5-5     # picks each role (all optional)
aurora fable haiku --resume <id>                       # shortcut: orchestrator and executor
aurora --executor haiku -c                             # the rest goes unchanged to claude
aurora --help                                          # shows the help
aurora --version                                       # shows the version
aurora template [pro|max|ultra]                        # prints a plan config template (JSONC)
```

Models: `fable`, `opus`, `sonnet` and `haiku`. All options and both shortcuts also accept a full ID, such as `claude-opus-5-6`.

Inside a session:

```
/aurora haiku sonnet   turns the mode on or swaps executor and oracle
/aurora off            turns it off
```

The orchestrator in use is the session's model; to switch it mid-session, use `/model`.

## The team

| Role | Function | `default` | `cheap` |
|---|---|---|---|
| orchestrator | plans, delegates, checks | opus | sonnet |
| explorer | searches the code and the documentation, without editing | haiku | haiku |
| oracle | architecture, hard debugging and review, without editing | opus, high | opus, medium |
| designer | UI and UX, with implementation | sonnet, medium | haiku |
| executor | implementation, mechanical tasks and tests | sonnet, medium | haiku |

Explorer and oracle cannot edit files (`Edit`, `Write` and `NotebookEdit` are blocked for them). They keep Bash, so this protects against mistakes, it is not isolation.

## Configuration

JSON or JSONC (supports `//` line comments, `/* ... */` block comments and trailing commas), read with the standard library:

- Global: `$XDG_CONFIG_HOME/aurora/config.jsonc` (or `.json`), or `~/.config/aurora/config.jsonc` (or `.json`).
- Project: `.aurora/config.jsonc` (or `.json`) at the root of the git repository, or in the current directory outside a repository.
- If both `config.json` and `config.jsonc` exist in the same folder, `aurora` stops with an error naming both files.

```jsonc
{
  "$schema": "https://raw.githubusercontent.com/Diaszano/aurora/main/config.schema.json",
  // Choose which preset runs when no --preset flag is passed.
  "preset": "default",
  "presets": {
    "default": {
      "oracle": { "model": "claude-opus-5-5", "effort": "high" },
      "explorer": { "model": "haiku" },
    },
  },
}
```

Precedence, from highest to lowest: options, project, global, built-in. Merging is field by field. A preset you create takes anything it leaves out from the built-in `default`. Changing only the `model` drops the inherited `effort`, because the accepted effort depends on the model.

- `$schema`: optional URI (or local clone path when offline) pointing to `config.schema.json` for editor autocomplete, hover docs, and validation. Ignored by `aurora` at runtime.
- `model`: `fable`, `opus`, `sonnet`, `haiku`, or an ID starting with `claude-`.
- `effort`: `low`, `medium`, `high`, `xhigh`, `max`, or `none` (clears an inherited effort while keeping the same model). The orchestrator does not accept `effort`: use `/effort` in the session.
- An unknown key, or an invalid role, preset, model or effort, is an error that shows the file path, and `claude` does not open. A missing file is not an error.
- The project config can only pick models and effort; it does not load prompts or commands, so cloning an unknown repository runs nothing.

### Plan templates

Run `aurora template` to list ready-made JSONC templates tailored to Anthropic's paid plans (December 2026 limits and model availability), or print one straight to your config file:

```bash
aurora template pro > ~/.config/aurora/config.jsonc
aurora template max > ~/.config/aurora/config.jsonc
aurora template ultra > ~/.config/aurora/config.jsonc
```

| Plan | Price & limits | Included models | Template presets |
|---|---|---|---|
| `pro` | $20/mo; 1x 5-hour & weekly limits | `opus`, `sonnet`, `haiku` (`fable` not included) | `pro`, `pro-saver`, `pro-deep` |
| `max` | $100/mo; 5x Pro 5-hour & weekly; `fable` 50% weekly cap | `fable`, `opus`, `sonnet`, `haiku` | `max`, `max-fable`, `max-saver` |
| `ultra` | $200/mo; 10x Pro weekly, no 5-hour limit; `fable` 50% weekly cap | `fable`, `opus`, `sonnet`, `haiku` | `ultra`, `ultra-fable`, `ultra-fast` |

The source files live in `templates/pro.jsonc`, `templates/max.jsonc` and `templates/ultra.jsonc` and are embedded in the binary.

## Installation

```bash
git clone git@github.com:Diaszano/aurora.git
cd aurora
claude plugin marketplace add "$PWD"
claude plugin install aurora@aurora
go build -o ~/.local/bin/aurora ./cmd/aurora
```

The plugin brings the skill, the agents and the hook. The `aurora` command in the terminal is the Go binary from the last step, because plugins do not create shell commands. It only works on macOS and Linux.

The plugin and the binary must be the same version, and `aurora` must be in the `PATH`. Without it, the mode does not turn on.

## Coming from orq

The project was called `orq` until 0.5.0. No old name works.

Close the open Claude Code sessions first. Without the old binary, they lose the edit guard without any message. Then run these commands:

```bash
claude plugin uninstall orq@orq
claude plugin marketplace remove orq
rm -f ~/.local/bin/orq
```

Then:

1. If you have a global config, move it before opening `aurora` for the first time: `mv ~/.config/orq ~/.config/aurora`. With `XDG_CONFIG_HOME` set, the folders are inside it. Without this, `aurora` opens with the `default` team and does not warn you.
2. In each project with a config, rename `.orq/` to `.aurora/`.
3. Follow the installation above, in a new clone. The old `orq` clone can then be deleted.
4. Open a new session.

## How it works

1. The `aurora` command (`cmd/aurora`) reads the options and the config, builds the team and opens `claude` with `--agents` (one agent per role, with the team's model and effort) and with `AURORA_TEAM` in the environment, a `role=model` list. The other arguments go through unchanged. The orchestrator's model goes in `--model` when it came from an option or the shortcut, and in `ANTHROPIC_MODEL` when it came from a preset or the config, so that a user's `--model` still wins. An `ANTHROPIC_MODEL` already exported in the shell loses to the preset's. `aurora` is replaced by `claude` (exec), which keeps the terminal, the signals and the exit code.
2. The hook calls `aurora hook`, which reads the state of the session and injects the rules from the `SKILL.md` embedded in the binary. A normal `claude`, without `/aurora` or `AURORA_TEAM`, gets no rules and no block. The state of each session is a file in `<user cache dir>/aurora/sessions/<session id>.json`: `~/Library/Caches` on macOS, `$XDG_CACHE_HOME` or `~/.cache` on Linux. Files older than 30 days are removed when a session starts. After editing `SKILL.md`, run `go build` again.
   - `SessionStart`: with `AURORA_TEAM`, turns the mode on, also when resuming a session that had `/aurora off`. It also hides `AURORA_TEAM` from the session's Bash, so a `claude` opened from inside does not inherit the mode. After compaction, it injects the rules again with the last `/aurora` choice, also in a plain `claude` where `/aurora` was used.
   - `/aurora` and `/aurora off`: the hook records the choice. Invalid arguments change nothing.
   - `PreToolUse`: blocks `Edit`, `Write` and `NotebookEdit` by the main session inside the project. These stay free: subagents, `.aurora/`, Markdown in `docs/` (both at the root of the git repository or worktree that holds the file, or of the project outside git), and everything outside the project. If the hook fails, the edit goes through and the error is shown.
3. The orchestrator delegates to `aurora:explorer`, `aurora:oracle`, `aurora:designer` and `aurora:executor`, each with the team's model.

## Limits

- Options that disable hooks, such as `--safe-mode`, prevent the mode from turning on.
- Bash and MCP tools that edit files can still change the project. Only `Edit`, `Write` and `NotebookEdit` are blocked.
- In a session opened in a worktree, the main checkout counts as outside the project, so edits there are not blocked.
- Without `aurora` in the `PATH`, `/aurora` is only an instruction. Nothing is recorded and nothing is blocked.
- Update the plugin and the binary together, then open a new session. An old binary with the new plugin turns the mode on, but without the guard and without recording `/aurora`.
- `--agents` cannot be combined with `aurora`: `aurora` stops with an error, instead of discarding one of the two teams.
- The config only applies when opening through `aurora`.

## Development

```bash
mise install                 # tools from mise.toml
mise run hooks               # installs the git hooks, once per clone
mise run ci                  # everything CI runs; spends no tokens
mise run plugin-validate     # needs Claude Code
```

The release writes the version to `plugin/.claude-plugin/plugin.json`. Claude Code reads the plugin directly from the clone folder, so there is no `plugin update` to run. To update both together: `git pull && go build -o ~/.local/bin/aurora ./cmd/aurora`, and open a new session.
