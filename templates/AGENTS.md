# Template Agent Guidance

This subtree contains Gitea Go templates.

- Keep template changes minimal and avoid whitespace-only churn.
- Follow nearby template structure and helper usage before adding new helpers.
- When formatting template files, use the repo workflow: `make fmt`.
- For template linting, use `make lint-templates` when the change is broad or
  risky.
- If a template change affects visible behavior, consider matching frontend or
  e2e coverage.
