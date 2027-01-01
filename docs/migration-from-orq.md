# Migrating from orq

The project was called `orq` until version `0.5.0`. None of the old names work anymore.

Close all open Claude Code sessions first. Without the old binary, running sessions lose the edit guard silently. Then remove the old plugin and binary:

```bash
claude plugin uninstall orq@orq
claude plugin marketplace remove orq
rm -f ~/.local/bin/orq
```

Next:

1. If you have a global config, move it before running `aurora` for the first time: `mv ~/.config/orq ~/.config/aurora`. If `XDG_CONFIG_HOME` is set, the directories live inside it instead. Without this step, `aurora` starts with the `default` team without warning.
2. In each project with a config, rename `.orq/` to `.aurora/`.
3. Install `aurora` by following the [installation instructions in README.md](../README.md#installation). Any old `orq` clone can then be removed.
4. Open a new Claude Code session.
