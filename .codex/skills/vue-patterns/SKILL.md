---
name: vue-patterns
description: Gitea frontend patterns for Vue 3 components, JavaScript modules, Webpack assets, htmx interactions, Vitest, and Playwright risk checks under web_src.
metadata:
  origin: codex-gitea
---

# Gitea Frontend Patterns

Use this skill for changes under `web_src/`, related templates, and
user-visible frontend behavior.

## Project Context

- Frontend source lives in `web_src/js` and `web_src/css`.
- The build uses Webpack.
- Some UI uses Vue 3 components; other flows use plain JavaScript modules,
  web components, htmx, and server-rendered templates.
- Unit tests use Vitest with happy-dom via `make test-frontend`.
- Browser flow tests use Playwright via `make test-e2e-sqlite#TestName`.

## Implementation Guidance

- Follow nearby components and modules rather than introducing a new directory
  or state-management pattern.
- Keep DOM selectors, data attributes, and template contracts stable unless the
  task requires changing them.
- Keep CSS changes localized and consistent with existing variables and
  component structure.
- Do not introduce a frontend dependency without an explicit task requirement.
- Preserve accessibility behavior: labels, focus order, keyboard access, and
  visible states.
- Avoid rebuilding generated frontend assets unless required by the repo
  workflow for the changed source.

## Testing

- Run `make test-frontend` for unit-level frontend changes.
- Run `make lint-frontend` when JavaScript, Vue, or CSS style risk is present.
- Use e2e only when user-visible navigation, cross-page interaction, or browser
  compatibility risk cannot be covered by unit tests.

## Final Review

Before finishing, check for unexpected changes under `public/`, generated
assets, locale files, and snapshots. Report which frontend checks were run.
