# Testing Reference

## Layers

- UT: package-level logic, query semantics, message encoding, and transport contracts.
- IT: HTTP routes, database fixtures, permissions, templates, and cross-service behavior.
- E2E: real browser navigation, forms, JavaScript, and DOM-visible results.
- Build: compilation and generated/bindata integration.
- Static/boundary: formatting, dependency isolation, forbidden imports, and artifact validation.

Run the smallest relevant command first. Broaden only after the targeted command passes. Record skipped and blocked layers explicitly.

## Portable Environment

- Honor `.tool-versions`; use the repository's configured version manager when the default shell lacks Go or Node.
- Do not persist another user's home-directory paths in reusable commands.
- Set `TAGS` only as required by the target package or build.
- If queues or local services conflict with integration tests, isolate or stop the service and record the action.

## Mailer Commands

```bash
go test -tags 'sqlite sqlite_unlock_notify' ./services/mailer/sender -count=1
go test -tags 'sqlite sqlite_unlock_notify' ./services/mailer/... -count=1
go test -tags 'sqlite sqlite_unlock_notify' ./tests/integration -run TestIncomingEmail -count=1
TAGS="bindata sqlite sqlite_unlock_notify" make build
git diff --check
if rg -l '"gopkg.in/gomail.v2"' --glob '*.go' | rg -v '^services/mailer/sender/'; then exit 1; fi
```

No E2E is required for the sender isolation unless implementation changes a browser-visible flow. A dependency download or toolchain failure is an environment failure only after the targeted product tests are separately evaluated.
