# Domain Model

## Bounded Context

- Context: Gitea 棕地变更交付 Harness。
- Responsibility: 将变更意图、行为基线、设计边界、实施步骤和验证证据连接成可反馈的闭环。
- Outside this context: Gitea 业务领域行为、具体重构实现和生产发布编排。

## Ubiquitous Language

| Term | Meaning | Not To Be Confused With |
| --- | --- | --- |
| Change Type | `feature`、`bugfix` 或 `behavior-preserving-refactor` | Git commit 类型 |
| Preserved Behavior | 重构前后必须一致的可观察行为 | 目标代码结构 |
| Behavior Baseline | 修改前由测试或明确观察形成的证据 | 新功能的 RED 测试 |
| Boundary Check | 验证依赖方向、包所有权或禁用引用的检查 | 用户行为验收测试 |
| Work Loop | Characterize、Move、Verify 的最小闭环 | 一次性大规模重写 |
| Verification Evidence | 实际执行的命令、观察结果、失败和风险 | 尚未运行的测试计划 |

## Core Concepts

| Concept | Kind | Responsibility |
| --- | --- | --- |
| Change Classification | Value Object | 选择适用的测试起点和交付约束 |
| Refactoring Contract | Value Object | 冻结保留行为、内部边界和兼容接口 |
| Work Loop | Domain Service | 推进一个小改动并立即验证 |
| Evidence Record | Entity | 累积基线、自动化、人工检查和剩余风险 |
| Harness | Domain Service | 读取仓库规则并协调 OpenSpec、测试与反馈 |

## Relationships

- Change Classification 决定 Work Loop 使用 RED 功能测试还是 GREEN 行为基线。
- Refactoring Contract 同时约束 Design、Implementation 和 Boundary Check。
- 每个 Work Loop 向 Evidence Record 追加实际结果，结果不符时返回 Specification 或 Design。
- Harness 只消费 `sdie-driven` 生成的 change 资产，不生成第二套任务文件。

## Invariants

- 行为保持重构不得把行为修复伪装成结构调整。
- 每个实现任务必须有最小验证路径。
- 未执行命令不得记录为通过。
- 依赖边界目标必须由自动检查或明确审查项验证。
- 个人绝对路径不得成为可复用 Harness 的必要前提。

## State Changes

| Trigger | Before | After | Rejected When |
| --- | --- | --- | --- |
| 创建 change | 未分类 | 已分类且范围冻结 | 未声明 change type 或非目标 |
| 建立基线 | 行为未知 | 保留行为有证据 | 基线失败且原因未记录 |
| 执行微步骤 | 基线为 GREEN | 结构改变且行为仍为 GREEN | 同时引入未声明行为变化 |
| 完成验证 | 实现完成 | 证据完整、风险已记录 | 只有计划而没有实际结果 |
