# Frontend Agent Guidance

This subtree contains Gitea frontend code. It uses Webpack, Vue 3 where present,
plain JavaScript modules, htmx, CSS, Vitest with happy-dom, and Playwright e2e
tests.

- Prefer existing `web_src/js` and `web_src/css` patterns over introducing a new
  frontend architecture.
- Do not add frontend dependencies unless the task explicitly requires it.
- For frontend behavior changes, start with `make test-frontend` and
  `make lint-frontend`.
- Use Playwright e2e only for user-visible flows, cross-page interaction, or
  regression risk that unit tests cannot cover.
- Keep text, accessibility labels, and responsive behavior consistent with
  nearby components.
- Avoid rebuilding or committing generated assets unless the source change
  requires it.
