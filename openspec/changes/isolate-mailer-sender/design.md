## Context

`services/mailer/mailer.go` 同时拥有逻辑消息、gomail 编码、SMTP LOGIN/NTLM、SMTP transaction、sendmail、dummy、transport 选择和 queue。`mail.go` 的 `SendTestMail` 也直接调用 gomail。父包测试通过 `ToMessage()` 观察编码，incoming integration test 独立使用 gomail 构造 SMTP fixture。

## Goals / Non-Goals

**Goals:**

- 让 sender 子包成为 gomail 的唯一源码依赖边界。
- 保持消息、transport、queue 和同步测试邮件行为。
- 保留仓库内 mailer 构造和异步调用形态。
- 让 `mailer.go` 只表达初始化与 queue orchestration。

**Non-Goals:**

- 不替换 gomail 或重新实现 MIME/SMTP。
- 不改变设置、日志、错误文案、超时或队列策略。
- 不为未来库设计超出当前需要的抽象。

## Decisions

1. `sender.Message` 拥有现有字段、构造器、header 设置、Message-ID 和私有 gomail 转换。父包使用 type alias 和薄 wrapper，避免 sender 反向 import mailer。
2. 自有 `Sender` interface 复制 gomail sender 的最小结构契约；具体 SMTP/sendmail/dummy 实现原样移动。
3. `sender.Send` 是 gomail 适配点，内部转换并调用 `gomail.Send`；父包不观察具体编码类型。
4. `mailer.Sender` 保持为可替换包变量，类型改为中立 interface。`LoginAuth` 与 `NtlmAuth` 由父包兼容 wrapper 委托。
5. 父包 compose tests 断言逻辑 `Message` 字段和 Body；最终 headers/MIME 由 sender characterization tests 覆盖。
6. incoming integration test 使用标准库可写 RFC 消息，避免测试代码形成第二个 gomail 边界。

## Current And Target Boundaries

Current:

```text
mailer.go ─┬─ gomail/MIME
           ├─ SMTP/auth/TLS
           ├─ sendmail/dummy
           └─ queue
mail.go ───── gomail test send
integration test ─ gomail fixture
```

Target:

```text
mailer compose ─> mailer facade/queue ─> sender contract ─> gomail adapter
                                                ├─ SMTP/auth/TLS
                                                ├─ sendmail
                                                └─ dummy
integration test ─> stdlib RFC fixture
```

Move sequence and rollback points:

1. Add sender message and encoding tests; rollback new package only.
2. Move auth/transports; rollback transport files while facade is unchanged.
3. Rewire queue and test mail; rollback parent facade and imports.
4. Remove `ToMessage` and external gomail imports after all tests pass.

## Compatibility

| Surface | Decision |
| --- | --- |
| Message fields and `SetHeader` | Preserve through type alias |
| `NewMessage*` | Preserve with parent wrappers |
| `LoginAuth` / `NtlmAuth` | Preserve with parent wrappers |
| `mailer.Sender` replacement | Preserve with neutral structural interface |
| `Message.ToMessage` | Remove intentionally because it leaks gomail |
| Runtime settings/errors/logs | Preserve exactly |
| HTTP/admin test-mail behavior | Preserve exactly |

## Risks / Trade-offs

- [Repeated private encoding in tests] → move existing Message-ID test and add one comprehensive MIME test to sender.
- [Exported compatibility wrappers add a small facade] → accept to avoid changing current call sites.
- [No real TLS/NTLM server coverage] → preserve code byte-for-byte where possible and cover auth state plus plain SMTP transaction.
- [Line count target can distort ownership] → accept 60–90 lines for queue file; measure responsibility first.

## Test Strategy

- Baseline: pinned Go 1.22.12 mailer package test before edits.
- Sender UT: headers, prefix, date, IDs, HTML/plain MIME, LOGIN, NTLM empty challenge, transport selection, dummy and SMTP transaction.
- Mailer UT: existing compose tests adapted to logical messages; full mailer subtree.
- IT: targeted `TestIncomingEmail` compiles and runs without gomail fixture.
- Static: repo-wide gomail import check and `mailer.go` responsibility/line check.
- Build: bindata SQLite build. E2E is not applicable.

## Migration / Rollback

No data or deployment migration. Each move is independently reversible; gomail remains in `go.mod` until a later replacement change.

## Open Questions

无。
