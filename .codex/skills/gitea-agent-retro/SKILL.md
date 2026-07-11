---
name: gitea-agent-retro
description: Post-task retrospective workflow for deciding when to update AGENTS.md or project skills after repeated Codex mistakes.
metadata:
  origin: codex-gitea
---

# Gitea Agent Retrospective

Use this skill after a task when Codex repeated a mistake or the user had to
give the same correction again.

## When To Update Guidance

Update `AGENTS.md` or a skill only when:

- The same issue has happened more than once.
- The fix is durable and repo-specific.
- The guidance would have prevented real rework.
- The rule is short enough to stay useful.

Do not add one-off preferences, task-specific details, or obvious engineering
advice.

## Where Guidance Belongs

- Root `AGENTS.md`: every-task repo conventions, commands, constraints, and done
  criteria.
- Nested `AGENTS.md`: subtree-specific rules.
- Skill: repeatable workflow with steps, checks, and output expectations.
- `.codex/rules`: command approval behavior outside the sandbox.
- `.codex/config.toml`: Codex runtime defaults.

## Retro Output

When recommending an update, provide:

- The repeated failure.
- The smallest guidance change.
- The target file.
- Why it belongs there instead of another layer.
