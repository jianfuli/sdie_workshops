# Domain Model

## Bounded Context

- Context: Gitea outbound mail delivery。
- Responsibility: 将已构造的邮件消息编码并通过配置的 transport 发送。
- Outside this context: 业务通知决策、模板内容、收件人选择、incoming email 处理和队列基础设施实现。

## Ubiquitous Language

| Term | Meaning | Not To Be Confused With |
| --- | --- | --- |
| Outbound Message | 单收件人的逻辑邮件及其头、主题和正文 | gomail 的具体 Message 类型 |
| Sender | 接收 envelope 与可写消息的 transport 契约 | 异步 mail queue |
| Transport | SMTP、sendmail 或 dummy 的发送实现 | 邮件协议配置对象 |
| Envelope From | SMTP/sendmail 命令使用的发件地址 | MIME `From` header |
| Encoded Message | 包含 MIME、头和正文的可发送字节流 | 业务模板正文 |

## Core Concepts

| Concept | Kind | Responsibility |
| --- | --- | --- |
| Outbound Message | Entity | 保存单收件人邮件的逻辑内容和 headers |
| Message Encoder | Domain Service | 应用主题前缀、纯文本/HTML、Date 和 Message-ID |
| Sender Contract | Value Object | 隔离具体邮件库与 transport |
| SMTP Transport | Domain Service | 建立连接、TLS、认证和 SMTP transaction |
| Sendmail Transport | Domain Service | 管理进程、参数、stdin 和退出错误 |
| Mail Queue | Domain Service | 异步交付 Outbound Message |

## Relationships

- Mailer 业务代码构造 Outbound Message 并提交 Mail Queue。
- Mail Queue 调用 sender package 的统一 Send 入口。
- Send 将 Outbound Message 编码为 Encoded Message，并交给选定 Transport。
- Transport 只依赖 Sender Contract，不依赖业务模板或通知模型。

## Invariants

- 每个 Outbound Message 只有一个 `To`，避免泄漏其他收件人。
- 显式 Message-ID 必须保留；缺失时生成确定性 ID。
- Envelope From 覆盖不改变 MIME From header。
- Transport 的协议选择、认证顺序、错误文本和日志语义保持不变。
- sender 子包外不得直接引用 gomail。

## State Changes

| Trigger | Before | After | Rejected When |
| --- | --- | --- | --- |
| 构造消息 | 无消息 | 逻辑消息可入队 | 邮件服务未配置时由调用方短路 |
| 编码消息 | 逻辑消息 | MIME 消息 | 编码失败时返回错误 |
| 异步发送 | 消息已构造 | 消息进入队列 | 队列 push 失败沿用现有忽略语义 |
| transport 发送 | MIME 消息 | SMTP/进程完成 | 连接、认证、写入或退出失败 |
