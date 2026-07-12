## Why

Gitea 的外发邮件依赖自 2016 年起停止维护的 `gopkg.in/gomail.v2`，而消息编码、SMTP、认证、sendmail、dummy transport 与队列目前混合在 442 行的 `services/mailer/mailer.go` 中。替换库之前需要先建立独立 sender 边界，使未来替换只修改该子包。

## Change Type

`behavior-preserving-refactor`

## What Changes

- 新建 `services/mailer/sender/`，承接消息编码、认证和所有发送 transport。
- 父 mailer 包只保留模板初始化、transport 选择入口、队列管理和兼容 facade。
- 将 `SendTestMail` 接到中立 sender 接口。
- 移除 sender 子包外所有 Go 源码对 gomail 的直接引用，包括测试。
- 增加消息编码、认证、transport 和依赖边界的 characterization evidence。

## Preserved Behaviors

- SMTP、SMTPS、STARTTLS、SMTP over Unix socket、sendmail 和 dummy 的选择及错误语义不变。
- From、To、Reply-To、自定义头、主题前缀、Date、Message-ID、纯文本与 HTML MIME 结果不变。
- envelope-from 覆盖、认证优先级、client certificate、HELO 和 sendmail 参数行为不变。
- `NewContext` 初始化保护、通知注册、模板加载、异步队列和日志级别不变。
- `SendTestMail` 在未配置邮件服务时返回 nil，其余错误继续同步返回。

## Non-Goals

- 不替换、升级或修补 gomail。
- 不修改任何邮件配置、协议选择、超时、认证或 TLS 行为。
- 不修复重构中发现的既有缺陷。
- 不增加 UI、路由、数据库或 locale 变化。

## Capabilities

### New Capabilities

- `outbound-mail-delivery`: 固化当前外发邮件消息编码、transport、队列和同步测试邮件的可观察行为。

### Modified Capabilities

- 无。

## Impact

- `services/mailer/` 的包结构、内部 Go API 和测试。
- `tests/integration/incoming_email_test.go` 的测试消息构造方式。
- `go.mod`/`go.sum` 保留 gomail，生产运行时行为不变。
