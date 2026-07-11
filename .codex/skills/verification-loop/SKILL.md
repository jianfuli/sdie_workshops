---
name: verification-loop
description: Gitea-specific verification workflow for selecting focused build, test, lint, generated-file, and diff checks before finishing a Codex task.
metadata:
  origin: codex-gitea
---

# Gitea Verification Loop

Use this skill near the end of a code change, before a PR summary, or whenever
the user asks whether the work is ready.

## Choose Checks By Change Type

- Go backend behavior: run `make test#TestName` for focused coverage, or
  `make test-backend` for broader risk.
- Frontend unit behavior: run `make test-frontend`.
- API behavior: run focused integration tests such as
  `make test-sqlite#TestName`; if Swagger changed, run generation/validation.
- User-visible flows: consider `make test-e2e-sqlite#TestName`.
- Backend lint or consistency risk: run `make lint-backend` or
  `make checks-backend`.
- Frontend lint or asset consistency risk: run `make lint-frontend` or
  `make checks-frontend`.
- Template formatting risk: run `make fmt` or `make lint-templates` when
  appropriate.

Do not default to the largest suite. Pick the smallest set that covers the
changed behavior and risk.

## Generated Files

Check whether the task requires updates to generated or derived files:

- Swagger template output for API changes.
- Bindata or public assets when source assets change.
- SVG assets when icon source changes.
- Frontend build outputs only when the repo workflow expects them.

Do not create generated-file churn unrelated to the task.

## Diff Review

Before finishing:

- Inspect `git diff --stat` and changed filenames.
- Confirm no unrelated user changes were edited or reverted.
- Look for dependency drift in `go.mod`, `go.sum`, `package.json`, and
  `package-lock.json`.
- Look for accidental locale changes outside `options/locale/locale_en-US.ini`.
- Check for secrets, tokens, private keys, or credential-like values.

## Final Report

Report:

- Commands run and their result.
- Checks skipped and why.
- Any remaining risk or follow-up.
