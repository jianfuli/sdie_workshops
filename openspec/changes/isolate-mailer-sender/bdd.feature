Feature: 外发邮件行为保持

  Scenario: 异步发送 HTML 通知邮件
    Given 邮件服务已配置且通知消息包含 HTML 正文
    When 消息被提交到 mail queue
    Then transport 收到单一收件人的邮件
    And 邮件同时包含纯文本和 HTML 正文
    And From、Reply-To、自定义 headers、主题和 Message-ID 与重构前一致

  Scenario: 同步发送测试邮件
    Given 邮件服务已配置
    When 管理员请求发送测试邮件
    Then 当前 transport 同步收到测试邮件
    And transport 错误原样返回给调用方

  Scenario: 使用 sendmail 发送
    Given 邮件协议配置为 sendmail
    When 系统发送外发消息
    Then sendmail 使用现有 envelope、参数和收件人执行
    And 系统关闭 stdin 并等待进程结束

  Scenario: 未配置邮件服务
    Given 邮件服务未配置
    When 调用测试邮件或初始化 mail context
    Then 系统不创建 transport 或 queue
    And 测试邮件调用返回 nil
