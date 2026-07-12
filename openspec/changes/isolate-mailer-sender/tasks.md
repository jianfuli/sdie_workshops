## 1. Baseline And Characterization

- [x] 1.1 Run the pinned-Go mailer package baseline and record the result
- [x] 1.2 Add sender message encoding and Message-ID characterization tests
- [x] 1.3 Add auth, transport selection, SMTP, sendmail, and dummy characterization tests

## 2. Sender Boundary

- [x] 2.1 Move Message, constructors, headers, MIME encoding, and gomail adapter into `services/mailer/sender`
- [x] 2.2 Move LOGIN/NTLM auth and SMTP transport without logic changes
- [x] 2.3 Move sendmail and dummy transports without logic changes

## 3. Mailer Integration

- [x] 3.1 Add parent Message/auth compatibility facade and neutral `Sender` variable
- [x] 3.2 Reduce `mailer.go` to initialization and queue orchestration
- [x] 3.3 Route `SendTestMail` through `sender.Send`
- [x] 3.4 Update mailer tests to verify logical composition through the neutral contract

## 4. Dependency Isolation

- [x] 4.1 Replace the incoming integration test's gomail fixture with a standard-library RFC message
- [x] 4.2 Verify all Go gomail imports are under `services/mailer/sender`

## 5. Verification

- [x] 5.1 Run sender and full mailer subtree unit tests
- [x] 5.2 Run targeted incoming email integration test
- [x] 5.3 Run bindata SQLite build and `git diff --check`
- [x] 5.4 Update verification evidence, SDIE cross-checks, and remaining risks
