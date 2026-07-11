---
name: gitea-review
description: Gitea-focused code review workflow for correctness, security, compatibility, missing tests, generated files, dependency drift, and PR readiness.
metadata:
  origin: codex-gitea
---

# Gitea Review

Use this skill for PR review, local diff review, commit review, or pre-submit
self-review.

## Review Priorities

Report findings first, ordered by severity:

- Correctness bugs and behavior regressions.
- Security, authorization, visibility, ownership, and secret-handling issues.
- API or database compatibility risks.
- Missing or insufficient tests for changed behavior.
- Generated-file, locale, or dependency drift.
- Maintainability issues that materially increase future risk.

Do not lead with style-only feedback unless it blocks project checks.

## What To Inspect

- Route, service, model, and permission boundaries.
- Error handling and user-visible messages.
- Database migrations and rollback/compatibility assumptions.
- API response compatibility and Swagger updates.
- Frontend accessibility, state, and template contracts.
- Test coverage and whether the selected tests match the risk.

## Output

Use concise review format:

- Findings with file and line references when possible.
- Open questions or assumptions.
- Brief summary only after findings.

If no actionable issues are found, say so and name any residual test gap.
