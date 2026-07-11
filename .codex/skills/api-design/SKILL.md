---
name: api-design
description: Gitea API v1 design and maintenance workflow covering routers/api, modules/structs, Swagger generation, compatibility, and integration tests.
metadata:
  origin: codex-gitea
---

# Gitea API Design

Use this skill when adding or changing API endpoints, request/response structs,
Swagger documentation, or API integration tests.

## Relevant Areas

- API routes and handlers: `routers/api/`.
- Public API structs: `modules/structs/`.
- Conversion and service logic: usually `services/`, `modules/`, or `models/`.
- Swagger output/templates: `templates/swagger/`.
- Integration coverage: `tests/integration/api_*_test.go`.

## Compatibility

- Preserve existing API behavior unless the task explicitly asks for a breaking
  change.
- Match nearby endpoint naming, authentication, permission checks, pagination,
  and error response patterns.
- Check GitHub API compatibility where the endpoint is part of a compatible
  surface.
- Keep response fields stable; do not rename or remove fields casually.

## Implementation Workflow

- Trace the route, handler, service, model, and conversion layers before
  editing.
- Add or update `modules/structs` types only when the public wire contract
  requires it.
- Add integration tests for changed API behavior.
- For Swagger-affecting changes, run `make generate-swagger` and
  `make swagger-validate` when practical.

## Verification

Prefer focused integration tests:

- `make test-sqlite#TestName`

For broader API changes, consider `make checks-backend` after focused tests.
