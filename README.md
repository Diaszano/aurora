# orq

[Português do Brasil](README.pt-BR.md)

Orchestrator mode for Claude Code: one model plans and delegates to a team of specialists.

```bash
orq                                                 # the team of the default preset, or the one from the config
orq --preset cheap                                  # another built-in preset
orq --oracle fable --executor claude-sonnet-5-5     # picks each role (all optional)
orq fable haiku --resume <id>                       # shortcut: orchestrator and executor
orq --executor haiku -c                             # the rest goes unchanged to claude
orq --help                                          # shows the help
orq --version                                       # shows the version
```

Models: `fable`, `opus`, `sonnet` and `haiku`. All options and both shortcuts also accept a full ID, such as `claude-opus-5-6`.

Inside a session:

```
/orq haiku sonnet   turns the mode on or swaps executor and oracle
/orq off            turns it off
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

JSON, read with the standard library:

- Global: `$XDG_CONFIG_HOME/orq/config.json`, or `~/.config/orq/config.json`.
- Project: `.orq/config.json` at the root of the git repository, or in the current directory outside a repository.

```json
{
  "preset": "default",
  "presets": {
    "default": {
      "oracle": { "model": "claude-opus-5-5", "effort": "high" },
      "explorer": { "model": "haiku" }
    }
  }
}
```

Precedence, from highest to lowest: options, project, global, built-in. Merging is field by field. A preset created by the user fills in what is missing from the built-in `default`. Changing only the `model` drops the inherited `effort`, because the accepted effort depends on the model.

- `model`: `fable`, `opus`, `sonnet`, `haiku`, or an ID starting with `claude-`.
- `effort`: `low`, `medium`, `high`, `xhigh` or `max`. The orchestrator does not accept `effort`: use `/effort` in the session.
- An unknown key, or an invalid role, preset, model or effort, is an error that shows the file path, and `claude` does not open. A missing file is not an error.
- The project config only picks models and effort; it does not load prompts or commands, so cloning an unknown repository runs nothing.

## Installation

```bash
git clone git@github.com:Diaszano/orq.git
cd orq
claude plugin marketplace add "$PWD"
claude plugin install orq@orq
go build -o ~/.local/bin/orq ./cmd/orq
```

The plugin brings the skill, the agents and the hook. The `orq` command in the terminal is the Go binary from the last step, because plugins do not create shell commands. It only works on macOS and Linux.

The plugin and the binary must be the same version, and `orq` must be in the `PATH`. Without it, the mode does not turn on.

## How it works

1. The `orq` command (`cmd/orq`) reads the options and the config, builds the team and opens `claude` with `--agents` (one agent per role, with the team's model and effort) and with `ORQ_TEAM` in the environment, a `role=model` list. The other arguments go through unchanged. The orchestrator's model goes in `--model` when it came from an option or the shortcut, and in `ANTHROPIC_MODEL` when it came from a preset or the config, so that a user's `--model` still wins. An `ANTHROPIC_MODEL` already exported in the shell loses to the preset's. `orq` is replaced by `claude` (exec), which keeps the terminal, the signals and the exit code.
2. The hook calls `orq hook`, which reads `ORQ_TEAM` and injects the rules from the `SKILL.md` embedded in the binary. Without the variable, it does nothing: the normal `claude` does not change. After editing `SKILL.md`, run `go build` again.
3. The orchestrator delegates to `orq:explorer`, `orq:oracle`, `orq:designer` and `orq:executor`, each with the team's model.

## Limits

- "The orchestrator does not edit files" is an instruction, not a technical block.
- Options that disable hooks, such as `--safe-mode`, prevent the mode from turning on.
- A `claude` opened from inside an `orq` session inherits the mode.
- A plugin and a binary of different versions leave the mode off, because the variable changed name. Fix it with `go build`.
- `--agents` cannot be combined with `orq`: `orq` stops with an error, instead of discarding one of the two teams.
- The config only applies when opening through `orq`.

## Development

```bash
mise install                 # tools from mise.toml
mise run hooks               # installs the git hooks, once per clone
mise run ci                  # everything CI runs; spends no tokens
mise run plugin-validate     # needs Claude Code
```

The release writes the version to `plugin/.claude-plugin/plugin.json`. Claude Code reads the plugin directly from the clone folder, so there is no `plugin update` to run. To update both together: `git pull && go build -o ~/.local/bin/orq ./cmd/orq`, and open a new session.
