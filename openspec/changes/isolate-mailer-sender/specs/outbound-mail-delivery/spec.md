## ADDED Requirements

### Requirement: 系统必须保持外发消息编码行为
系统 SHALL 为每个外发消息编码 From、单一 To、可选 Reply-To、自定义 headers、主题、日期、自动响应抑制和 MIME 正文。

#### Scenario: 编码 HTML 邮件
- **WHEN** 消息包含 HTML 正文且未强制纯文本
- **THEN** 编码结果同时包含由 HTML 转换的纯文本和原始 HTML alternative

#### Scenario: 强制纯文本发送
- **WHEN** 邮件配置启用 `SendAsPlainText`
- **THEN** 编码结果只包含纯文本正文

#### Scenario: 生成 Message-ID
- **WHEN** 消息未提供 `Message-ID`
- **THEN** 系统根据日期、收件人、主题、正文和域名生成现有格式的确定性 ID
- **AND** 显式提供的 `Message-ID` 不被覆盖

### Requirement: 系统必须保持 SMTP transport 行为
系统 SHALL 按当前配置支持 SMTP、SMTPS、STARTTLS 和 Unix socket，并保持 HELO、客户端证书、认证、envelope 和错误语义。

#### Scenario: 选择认证方式
- **WHEN** SMTP server 公告多个受支持认证机制
- **THEN** 系统按 CRAM-MD5、PLAIN、LOGIN、NTLM 的现有优先级选择认证

#### Scenario: 覆盖 envelope from
- **WHEN** 配置启用 `OverrideEnvelopeFrom`
- **THEN** SMTP MAIL 命令使用配置的 envelope 地址
- **AND** MIME From header 保持消息中的地址

### Requirement: 系统必须保持 sendmail transport 行为
系统 SHALL 使用配置路径、envelope 参数、额外参数、收件人、超时、进程属性和 CRLF 转换调用 sendmail。

#### Scenario: sendmail 转换 CRLF
- **WHEN** `SendmailConvertCRLF` 已启用
- **THEN** 系统写入 sendmail stdin 前把 CRLF 转换为 LF
- **AND** 始终关闭 stdin 并等待进程结束

### Requirement: 系统必须保持 transport 选择和测试邮件行为
系统 SHALL 为 `sendmail` 选择 sendmail transport、为 `dummy` 选择日志 transport，并为其他邮件协议选择 SMTP transport。

#### Scenario: 同步发送测试邮件
- **WHEN** 管理入口请求发送测试邮件且邮件服务已配置
- **THEN** 系统通过当前 Sender 同步发送并返回 transport 错误

#### Scenario: 未配置邮件服务
- **WHEN** 管理入口请求发送测试邮件且邮件服务未配置
- **THEN** 系统返回 nil 且不尝试发送

### Requirement: 系统必须保持异步队列行为
系统 SHALL 在 mail context 初始化时注册通知、加载模板、选择 transport、创建 mail queue，并异步提交每个单收件人消息。

#### Scenario: 重复初始化
- **WHEN** mail queue 已存在或邮件服务未配置
- **THEN** `NewContext` 不创建第二个队列

#### Scenario: 发送队列消息
- **WHEN** queue worker 收到外发消息
- **THEN** 系统编码并使用当前 Sender 发送该消息
- **AND** 成功和失败沿用现有日志语义
