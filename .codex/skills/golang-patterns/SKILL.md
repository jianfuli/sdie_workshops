---
name: golang-patterns
description: Gitea Go implementation patterns covering package placement, error handling, context, depguard constraints, and focused backend verification.
metadata:
  origin: codex-gitea
---

# Gitea Go Patterns

Use this skill for Go changes in `models/`, `modules/`, `routers/`,
`services/`, `cmd/`, and `tests/`.

## Repository Patterns

- Follow existing package boundaries before adding new packages.
- Keep models, service logic, route handlers, and conversion code in their
  established layers.
- Prefer explicit error returns with useful context.
- Pass `context.Context` where nearby code expects it.
- Keep exported APIs stable unless the task requires changing them.
- New Go files use the Gitea copyright header.

## Lint And Dependency Constraints

- Go code is formatted with gofumpt via `make fmt`.
- The repo lint config forbids several imports. In particular, use
  `code.gitea.io/gitea/modules/json` instead of `encoding/json`.
- Do not add `io/ioutil`; use `io` or `os`.
- Do not use `gopkg.in/ini.v1` directly; use Gitea configuration helpers.
- Do not change `go.mod` or `go.sum` unless required, and explain why.

## Testing

- Add or update tests near the changed package when behavior changes.
- Use focused tests first: `make test#TestName`.
- Use `make test-backend` for broader backend risk.
- Use `make test-sqlite#TestName` for integration behavior.
- Consider `make lint-backend` or `make checks-backend` before finishing risky
  backend changes.
