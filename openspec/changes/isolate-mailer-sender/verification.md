# Verification

## Artifact Alignment

- [x] Delivered behavior matches the OpenSpec requirements
- [x] BDD scenarios match delivered behavior
- [x] Domain terms remain consistent across artifacts and code
- [x] HLD and APL contract match the implementation

## Behavior Baseline

| Scope | Command or observation | Pre-change result | Post-change result |
| --- | --- | --- | --- |
| Mailer package | `mise exec -- go test -tags 'sqlite sqlite_unlock_notify' ./services/mailer -count=1` | Passed with Go 1.22.12 in 1.827s | Passed in full subtree; mailer package 1.983s |
| Gomail imports | `rg -n '"gopkg.in/gomail.v2"' --glob '*.go'` | `mailer.go`, `mail.go`, and incoming integration test import gomail | Only `sender/message.go` and `sender/sender.go` |
| Queue file | `wc -l services/mailer/mailer.go` | 442 lines with mixed responsibilities | 68 lines, initialization and queue only |

## Automated Evidence

| Scope | Command | Result |
| --- | --- | --- |
| Sender UT | `mise exec -- go test -tags 'sqlite sqlite_unlock_notify' ./services/mailer/sender -count=1` | Passed; includes MIME, auth, SMTP, sendmail and dummy tests |
| Mailer UT | `mise exec -- go test -tags 'sqlite sqlite_unlock_notify' ./services/mailer/... -count=1` | Passed; mailer, incoming and sender packages |
| Integration | `mise exec -- go test -tags 'sqlite sqlite_unlock_notify' ./tests/integration -run TestIncomingEmail -count=1` | Passed in 3.789s |
| Build | `LDFLAGS='' TAGS='bindata sqlite sqlite_unlock_notify' mise exec -- make build` | Passed after restoring lockfile frontend dependencies and clearing incompatible shell Ruby LDFLAGS |
| Static | `git diff --check` | Passed |
| Dependency boundary | `if rg -l '"gopkg.in/gomail.v2"' --glob '*.go' \| rg -v '^services/mailer/sender/'; then exit 1; fi` | Passed: no sender-external imports; the two adapter imports are expected |

## Compatibility Evidence

| Surface | Expected | Observed | Result |
| --- | --- | --- | --- |
| Message encoding | Headers, IDs, subject and MIME unchanged | Characterization tests preserve HTML/plain, headers, prefix and IDs | Passed |
| Transports | SMTP/sendmail/dummy behavior unchanged | Local SMTP transaction, sendmail args/CRLF and dummy error tests pass | Passed |
| Queue | Initialization and async flow unchanged | Existing mailer tests pass; queue file only delegates through neutral sender | Passed |
| Test mail | Nil without config; errors returned with config | Added and passed `TestSendTestMail` | Passed |

## Manual Evidence

| Scenario | Observation | Result |
| --- | --- | --- |
| E2E | No browser-visible behavior is in scope | Skipped by design |

## Failures And Debugging

- Initial pinned-Go baseline could not let mise install Go inside the sandbox. Reran with approved access; Go 1.22.12 installed and the baseline passed.
- First full build stopped because the existing `node_modules` marker was incomplete and `webpack-cli` was absent. Restored dependencies with `npm install --no-save` from `package-lock.json`.
- Second build reached final link but inherited `LDFLAGS=-L/opt/homebrew/opt/ruby/lib`, which Go's internal linker rejected. Reran with only that shell-level variable cleared; the repository's own linker flags remained and build passed.

## Remaining Risks

- Real external SMTP TLS/auth and a production system sendmail were not exercised; local SMTP and temporary sendmail characterization plus full build cover the moved logic.

## Independent Forward Review

- A read-only subagent reviewed the updated Skill against the Mailer request and confirmed AGENTS loading, unique OpenSpec assets, GREEN baseline, package contract, Characterize-Move-Verify, and layered evidence.
- Its three findings were closed before submission: UT evidence was aligned, all public sender signatures were frozen, and the gomail boundary command now fails only for sender-external imports.

## SDIE Cross-Checks

- [x] Business Analysis x Technical Design: preserved mail behavior maps to the sender domain and package contract.
- [x] Business Analysis x Engineering Implementation: the sender vertical slice compiles and sends through local transports.
- [x] Business Analysis x Quality Verification: BDD behavior is covered by Mailer UT and targeted IT.
- [x] Technical Design x Engineering Implementation: parent facade and sender package obey the frozen signatures and dependency direction.
- [x] Technical Design x Quality Verification: package contract, line target and forbidden-import boundary checks pass.
- [x] Engineering Implementation x Quality Verification: sender UT, mailer subtree UT, incoming IT and full build pass.
