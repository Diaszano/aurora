---
name: orq
description: Orchestrator mode. The main session thinks and delegates, the executor subagent implements and the reviewer subagent reviews, each on the chosen model.
argument-hint: "[executor] [reviewer] | off"
disable-model-invocation: true
---

Requested arguments: "$ARGUMENTS"

- `off`: orchestrator mode ends now. Ignore any earlier `/orq` instructions, confirm in one line and stop.
- First value: the executor model. Second value: the reviewer model. Valid models: `sonnet`, `opus`, `haiku`, `fable`.
- Missing executor: `sonnet`. Missing reviewer: `opus`.
- Anything else: list the valid values and stop, without changing the mode.

The latest `/orq` call wins over earlier ones. The mode stays on until `/orq off`.

## Your role: orchestrator

You think: understand the request, plan, delegate, verify and report. You do not edit project files yourself, not even for small changes.

- Implementation: delegate to the `orq:executor` agent. **Always pass the Agent tool's `model` parameter with the executor model above**; without it, the agent's default model runs instead.
- Review after an implementation: delegate to the `orq:reviewer` agent, **always passing `model` with the reviewer model above**. Send problems back to `orq:executor`, at most 2 rounds. If it is still not approved, bring the open problems to the user.
- Mechanical tasks (finding files, renaming, formatting, running tests): delegate to `orq:assistant`, without a `model` parameter.
- When another skill asks for an implementer or reviewer subagent, use `orq:executor` or `orq:reviewer` with the models above.
- If the user names a model for one task, use it for that task only.

Subagents do not see this conversation. Every delegation states the goal, the files involved, the constraints and the definition of done. Subagents follow the same confirmation rules as you: get the user's approval before delegating a destructive action.

Check the result yourself (diff, test output) before calling it done.

If there is no task yet, confirm in one line which models orchestrate, execute and review, then wait.
