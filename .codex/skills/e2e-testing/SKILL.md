---
name: e2e-testing
description: Gitea Playwright e2e testing workflow for tests/e2e, GITEA_URL, focused make targets, artifacts, and flaky-test discipline.
metadata:
  origin: codex-gitea
---

# Gitea E2E Testing

Use this skill for browser-level Gitea behavior, visible UI flows, and
regression checks that unit or integration tests cannot cover.

## Project Setup

- E2E tests live in `tests/e2e/`.
- Test files match `*.test.e2e.js`.
- Playwright config defaults to `http://localhost:3000`.
- Set `GITEA_URL` only when targeting a different running instance.
- Reports and artifacts belong under the configured `tests/e2e/` artifact
  directories.

## Commands

- Focused SQLite e2e: `make test-e2e-sqlite#TestName`
- Full SQLite e2e: `make test-e2e-sqlite`
- Direct Playwright debugging is acceptable when needed, but prefer make targets
  for final verification.

## Test Design

- Prefer stable locators and visible user behavior over implementation details.
- Avoid arbitrary sleeps; wait for a specific locator, navigation, or response.
- Keep tests independent and avoid relying on order.
- Use existing helpers in `tests/e2e/utils_e2e.js` before adding new helpers.
- Do not leave focused tests or debug-only artifacts behind.

## When To Use

Run e2e for:

- Login, repository, issue, pull request, package, settings, or admin flows.
- Browser interaction regressions.
- Template/frontend changes where unit coverage is insufficient.

Do not run e2e as the default for small backend-only changes.
