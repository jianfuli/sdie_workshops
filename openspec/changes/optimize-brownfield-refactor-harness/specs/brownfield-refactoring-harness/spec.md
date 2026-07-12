## ADDED Requirements

### Requirement: Change 必须声明交付类型
Harness SHALL 要求非平凡 change 声明为 `feature`、`bugfix` 或 `behavior-preserving-refactor`，并使用与类型匹配的验证起点。

#### Scenario: 行为保持重构使用行为基线
- **WHEN** change 被分类为 `behavior-preserving-refactor`
- **THEN** 规格和验证资产记录修改前可观察行为
- **AND** 实现任务不得包含未声明的行为变化

#### Scenario: 功能或缺陷变更使用 RED 证据
- **WHEN** change 被分类为 `feature` 或 `bugfix`
- **THEN** 实现前由失败测试或等价的失败场景表达目标行为

### Requirement: Harness 必须使用唯一 OpenSpec 资产体系
Harness MUST 只使用当前 change 下由 `sdie-driven` schema 跟踪的 artifact 作为规格、设计、任务和验证来源。

#### Scenario: 创建实施计划
- **WHEN** agent 为非平凡 change 生成规划资产
- **THEN** 资产位于 OpenSpec 解析出的 change root
- **AND** 不创建并行的 `tasks/spec.md`、`tasks/plan.md` 或 `tasks/todo.md`

### Requirement: 行为保持重构必须冻结兼容边界
Harness SHALL 要求重构记录保留行为、内部边界目标、兼容接口、非目标和回滚策略。

#### Scenario: 冻结 package contract
- **WHEN** 重构改变包结构或依赖方向
- **THEN** contract 记录重构前后入口、输入、输出、副作用和错误语义
- **AND** verification 包含依赖边界检查

### Requirement: 每个重构微步骤必须闭环验证
Harness SHALL 将行为保持重构拆分为 Characterize、Move、Verify 微循环，并在证据与设计不一致时返回规格或设计。

#### Scenario: 移动代码后行为保持
- **WHEN** 一个职责被移动到新边界
- **THEN** agent 运行最小相关测试
- **AND** 只有观察结果与基线一致时才继续下一步

### Requirement: 验证证据必须真实且可移植
Harness MUST 只把实际执行结果记录为证据，并避免将个人绝对路径作为可复用命令的前提。

#### Scenario: 环境导致验证失败
- **WHEN** 验证命令因本地工具链或外部依赖失败
- **THEN** evidence 将其记录为环境失败并保留错误摘要
- **AND** 不把该命令声明为通过

#### Scenario: 在另一工作站使用 Harness
- **WHEN** agent 加载 Skill 和测试参考
- **THEN** 命令从仓库配置与当前环境推导
- **AND** 不依赖另一用户主目录中的可执行文件
