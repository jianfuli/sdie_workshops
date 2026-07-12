# High-Level Design

## Scope

- In scope: `sdie-driven` schema、模板、指南、仓库规则和 `sdie-harness-loop` Skill 的一致性。
- Out of scope: Gitea 运行时代码、历史 change 回填和 gomail 拆分实现。

## Impacted Layers

| Layer | Responsibility | Expected Change |
| --- | --- | --- |
| Entry point | 根 `AGENTS.md` 与 Skill metadata | 增加重构分类和触发条件 |
| OpenSpec schema | Artifact 指令和依赖 | 在现有 artifact 中表达行为保持约束 |
| Templates / guides | 规划与验证结构 | 增加基线、边界和微循环字段 |
| Skill | 执行时指导 | 删除第二套资产和个人路径 |
| Tests | Schema、Skill、前向试点 | 静态验证和真实 Mailer change 验证 |

## Proposed Flow

1. Agent 读取仓库和最近目录的 `AGENTS.md`。
2. Agent 用 OpenSpec 创建 change，并声明 Change Type。
3. `sdie-driven` 生成唯一的规格、设计、契约、任务和验证资产。
4. 行为保持重构先建立 GREEN 基线，再按 Characterize、Move、Verify 循环推进。
5. Schema validation、Skill validation 和真实试点共同验证 Harness。

## Data And State

- Inputs: 用户需求、仓库约束、相邻代码与测试、OpenSpec change 状态。
- Outputs: change artifacts、代码或文档改动、真实验证证据。
- Persistence: `openspec/changes/<change-id>/` 和 `verification.md`。
- Pagination or ordering: 按 `openspec status` 返回的 artifact 依赖顺序推进。

## Failure Modes

| Failure | User-Visible Behavior | Handling |
| --- | --- | --- |
| Schema 与 Skill 冲突 | Agent 生成重复资产 | OpenSpec schema 为唯一来源，Skill 只引用它 |
| 重构混入行为修复 | 验收结果偏离基线 | 停止并拆出新 change |
| 个人环境命令不可用 | 验证无法复现 | 从当前环境推导并记录环境失败 |
| 模板升级破坏历史 change | Active change 无法解析 | 保留 artifact ID、官方字段和依赖兼容性 |

## Risks And Validation

- Risk: 通用模板为简单功能增加少量字段；Validation: 字段允许不适用时明确写 N/A。
- Risk: Skill 改造后触发范围过宽；Validation: quick validation 与 Mailer 前向试点。
- Risk: 删除旧模板遗漏引用；Validation: `rg` 检查旧 `tasks/*` 路径不存在。
