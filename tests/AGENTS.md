# Test Agent Guidance

This subtree contains Gitea integration, e2e, fuzz, and related test assets.

- Prefer focused tests before broad suites.
- SQLite integration tests are the default first integration target:
  `make test-sqlite#TestName`.
- E2E tests live in `tests/e2e/` and use files matching `*.test.e2e.js`.
- Set `GITEA_URL` only when targeting a non-default server; the default base URL
  is `http://localhost:3000`.
- Test-created repositories, indexes, reports, snapshots, and artifacts must be
  written to temporary or configured test artifact directories, not random source
  tree paths.
- If a test changes files unexpectedly, fix the test setup rather than hiding
  the files in `.gitignore`.
