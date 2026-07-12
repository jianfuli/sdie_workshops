Feature: 棕地局部重构交付 Harness

  Scenario: Agent 规划行为保持重构
    Given 一个已分类为 behavior-preserving-refactor 的 change
    When agent 准备实施该 change
    Then change 记录保留行为、兼容边界和非目标
    And agent 在移动代码前记录 GREEN 行为基线

  Scenario: Agent 完成一个重构微步骤
    Given 当前行为基线已通过
    When agent 移动一个职责到目标边界
    Then agent 立即运行最小相关验证
    And 只有行为与基线一致时才继续下一步

  Scenario: 重构暴露未声明的行为问题
    Given 当前 change 只允许结构变化
    When 验证发现现有行为可能需要修复
    Then agent 将问题记录为剩余风险或后续 change
    And 当前实现不顺便改变该行为

  Scenario: 验证受本地环境阻塞
    Given 一个验证命令已经实际执行
    When 命令因工具链或外部依赖失败
    Then verification 记录命令和错误摘要
    And 不把失败记录为产品行为通过
