# Agent Guidance

This repository is Gitea, a Go 1.22 project with module path
`code.gitea.io/gitea`. Keep this file short and practical. Detailed contributor
policy stays in `CONTRIBUTING.md`; this file is for instructions Codex should
use on every task.

## Project Map

- Backend domain code: `models/`, `modules/`, `routers/`, `services/`.
- Web templates: `templates/`.
- Frontend source: `web_src/js/` and `web_src/css/`.
- Integration and e2e tests: `tests/integration/` and `tests/e2e/`.
- Generated/public assets include `public/`, `modules/*/bindata.go`, Swagger
  templates, SVG assets, and built frontend files.

## Workflow

- Inspect before editing. Use `rg` and nearby tests to understand existing
  patterns, call paths, and ownership boundaries.
- Keep patches focused on the requested behavior. Do not do opportunistic
  rewrites, formatting churn, dependency updates, or generated-file changes.
- Work with any existing dirty worktree changes. Do not revert unrelated user
  edits.
- Ask before guessing product intent, compatibility policy, or security
  invariants. Discover code locations, commands, and local conventions from the
  repo first.

## Commands

- Backend unit tests: `make test-backend`
- Focused Go tests: `make test#TestName`
- Frontend unit tests: `make test-frontend`
- SQLite integration tests: `make test-sqlite#TestName`
- SQLite e2e tests: `make test-e2e-sqlite#TestName`
- Backend lint/checks: `make lint-backend`, `make checks-backend`
- Frontend lint/checks: `make lint-frontend`, `make checks-frontend`
- Formatting: `make fmt`

Pick the smallest verification that covers the risk. If a relevant check was
not run, say why in the final response.

## Gitea Constraints

- Use `modules/json`; do not add new `encoding/json` imports.
- API changes must consider `routers/api/`, `modules/structs`, Swagger
  generation, and integration coverage.
- Do not manually edit non-English locale files unless the task explicitly
  requires it. English locale changes belong in `options/locale/locale_en-US.ini`.
- Change `go.mod`, `go.sum`, `package.json`, or `package-lock.json` only when
  the task requires a dependency change, and explain why.
- Update generated files only when the related source change requires it.
- New Go files use the standard Gitea copyright header.
- Never print, commit, or write secrets, tokens, private keys, or credentials.

## Done

Before finishing, review the diff for unrelated churn, confirm required
generated files are handled, run relevant validation when practical, and report
the commands run plus any checks skipped.
