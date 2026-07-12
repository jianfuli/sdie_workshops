# Repository Map

## Ownership

- `cmd/`: command and service bootstrap.
- `routers/web`: server-rendered web routes.
- `routers/api`: REST API routes.
- `models`: persistence models, query options, and model tests.
- `services`: workflows coordinating models, modules, and side effects.
- `modules`: reusable infrastructure, configuration, Git operations, and helpers.
- `templates`: Go templates.
- `web_src`: JavaScript, Vue, CSS, and frontend resources.
- `tests/integration`: HTTP, database fixture, permission, and rendered-template tests.
- `tests/e2e`: real browser workflows.

Read the nearest directory-level `AGENTS.md` before choosing an owner. Reuse adjacent package patterns and do not introduce a global abstraction for a single slice.

## Mailer Slice

- `services/mailer/mailer.go`: outgoing mail initialization, transports, message encoding, and queue in the pre-refactor baseline.
- `services/mailer/mail.go`: mail composition and synchronous test-mail entry point.
- `services/mailer/mail*_go`: domain-specific outgoing message composition.
- `services/mailer/*_test.go`: message composition and encoding tests.
- `tests/integration/incoming_email_test.go`: incoming email behavior and a test-only SMTP client.
- `modules/setting`: mail protocol, authentication, TLS, sendmail, and message configuration.

Target ownership for the isolation refactor:

- `services/mailer`: template composition, notifier integration, initialization, and queue management.
- `services/mailer/sender`: transport-neutral outbound message, MIME encoding, authentication, SMTP, sendmail, dummy transport, and the only direct gomail import.
