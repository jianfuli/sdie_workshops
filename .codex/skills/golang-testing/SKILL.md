---
name: golang-testing
description: Gitea Go testing workflow for focused unit tests, SQLite integration tests, fixtures, temporary files, and backend verification.
metadata:
  origin: codex-gitea
---

# Gitea Go Testing

Use this skill when writing or updating Go tests.

## Test Selection

- Package/unit behavior: `make test#TestName`.
- Broader backend confidence: `make test-backend`.
- API or full application behavior: `make test-sqlite#TestName`.
- Migration behavior: use the migration-specific make targets when relevant.

Prefer focused tests while developing, then broaden only when the changed surface
or risk warrants it.

## Test Style

- Follow nearby test helpers and fixture patterns.
- Use table-driven tests when they make cases clearer.
- Keep assertions specific enough to diagnose failures.
- Avoid sleeps and timing-sensitive tests when a deterministic condition is
  available.
- Use temporary directories for generated repositories, indexes, and files.
- Do not let tests write untracked files into the source tree.

## Integration Tests

- SQLite is the default first integration target.
- Add integration coverage for API, permissions, repository state, migrations,
  and cross-layer behavior.
- Reuse existing helpers in `tests/integration` before adding new setup code.

## Final Check

If tests unexpectedly modify the worktree, fix the test setup. Do not hide the
result by adding files to `.gitignore`.
