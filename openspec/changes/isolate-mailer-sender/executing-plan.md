# Executing Plan

## Sequence

- [x] Confirm spec, BDD, HLD, and APL contract are aligned
- [x] Establish the GREEN mailer package baseline
- [x] Characterize message encoding and neutral sender contract
- [x] Move message encoding, auth, SMTP, sendmail, and dummy one responsibility at a time
- [x] Integrate queue and synchronous test mail against the frozen contract
- [x] Remove gomail references outside sender and update incoming test fixture
- [x] Run targeted, broader, build, and boundary verification
- [x] Capture verification evidence

## Work Loop

1. Characterize the current observable behavior.
2. Move one responsibility without changing behavior.
3. Run sender or mailer package tests and the gomail boundary check.
4. Feed discrepancies back into Specification or Design before continuing.

## Parallel Slices

| Slice | Owner | Inputs | Output | Evidence |
| --- | --- | --- | --- | --- |
| Message/encoding | sender | Message contract | message.go + tests | sender UT |
| Auth/transports | sender | setting and Sender contract | auth/smtp/sendmail files | sender UT |
| Queue/facade | mailer | compatibility contract | thin mailer.go + wrappers | mailer UT |
| Test fixture | integration test | RFC message behavior | stdlib fixture | targeted IT |

## Integration Points

- Sender must not import parent mailer.
- Parent type alias must preserve Message fields and `SetHeader`.
- Queue and `SendTestMail` must call the same `sender.Send` adapter.
- The boundary check must fail on every gomail import outside `services/mailer/sender`; imports inside the adapter are expected.

## Remaining Risks

- Full SMTP TLS and real sendmail are not available in every local environment; targeted unit coverage and build remain mandatory, and unavailable external checks are recorded.
