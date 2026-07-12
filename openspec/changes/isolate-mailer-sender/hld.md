# High-Level Design

## Scope

- In scope: 外发消息 DTO/MIME 编码、SMTP 认证与 transport、sendmail、dummy、queue 与同步测试邮件的连接方式。
- Out of scope: 通知业务、模板内容、incoming email、配置变更和 gomail 替换。

## Impacted Layers

| Layer | Responsibility | Expected Change |
| --- | --- | --- |
| Mailer entry points | `NewMessage*`, `SendAsync`, `SendTestMail`, `NewContext` | 保持调用形态，委托 sender |
| Sender package | 编码、认证和 transports | 新建独立子包 |
| Queue | 选择 transport 并发送消息 | 调用中立 sender API |
| UI or API | 管理员测试邮件入口 | 无行为变化 |
| Tests | 消息、transport、incoming SMTP fixture | 按新边界拆分并移除外部 gomail 引用 |

## Proposed Flow

1. Mailer 业务代码通过 facade 构造 `*mailer.Message`。
2. `Message` 实际由 sender package 拥有，父包使用 type alias 保持调用方稳定。
3. Queue 或 `SendTestMail` 调用 `sender.Send(Sender, message)`。
4. sender 内部完成 gomail 编码并调用中立 `Sender` transport。
5. SMTP、sendmail 或 dummy 保持原实现和配置读取方式。

## Data And State

- Inputs: 逻辑消息、`setting.MailService`、queue context。
- Outputs: MIME 字节流、SMTP transaction、sendmail process 或 dummy log。
- Persistence: 无。
- Pagination or ordering: queue 内按收到的 item 顺序逐条发送，保持现状。

## Failure Modes

| Failure | User-Visible Behavior | Handling |
| --- | --- | --- |
| SMTP 连接/认证/写入失败 | 邮件未发送 | 保持现有 error wrapping 和 queue error log |
| sendmail stdin/进程失败 | 邮件未发送 | 保持错误优先级并等待进程 |
| queue 未初始化 | 现有调用语义 | 不在本重构修复 |
| MIME 转换失败 | 退回现有纯文本路径 | 保持 warning 和编码行为 |

## Risks And Validation

- Risk: type alias 与 facade 形成 import cycle；Validation: sender 不引用父 mailer 包。
- Risk: `ToMessage()` 移除导致测试遗漏最终 MIME；Validation: sender package 接管编码 characterization tests。
- Risk: transport 移动改变错误或配置语义；Validation: 原代码按职责原样移动并运行包测试。
- Risk: 测试仍在 sender 外引用 gomail；Validation: repo-wide `rg` boundary check。
