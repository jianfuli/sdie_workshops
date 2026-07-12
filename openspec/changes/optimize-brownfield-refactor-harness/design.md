## Context

仓库级 `AGENTS.md` 已规定 `openspec/schemas/sdie-driven/` 是唯一 change 模板来源，但当前未跟踪的 `sdie-harness-loop` 仍要求 `tasks/spec.md`、`tasks/plan.md`、`tasks/todo.md`。Skill 的测试参考还包含其他工作站的绝对路径。现有 schema 对功能交付完整，但没有显式区分 RED 功能开发与 GREEN 行为保持重构。

## Goals / Non-Goals

**Goals:**

- 保持单一 OpenSpec artifact graph。
- 让行为保持重构拥有明确基线、边界契约、微循环和依赖检查。
- 让 Skill 可由仓库配置和当前环境驱动。
- 使用 Mailer 拆分验证流程能指导真实棕地工作。

**Non-Goals:**

- 不新增 artifact ID 或改变 active change 的 apply gate。
- 不维护独立于 schema 的文档模板。
- 不把所有 transport 或框架细节写入通用 Skill。

## Decisions

1. **在现有 artifact 中扩展重构语义。** 保留 OpenSpec 1.6.0 官方 artifact 和 SDIE 扩展，只给模板与指令增加 Change Type、Preserved Behaviors、Compatibility 和 Boundary Check。相比新增 `refactor-*` artifact，这能保持现有 change 兼容。
2. **APL contract 泛化为 application/page/package contract。** 保留 artifact ID 和文件名，通过 `type` 与 `entrypoint` 字段表达 HTTP 或 Go package 入口。
3. **按 change type 选择测试起点。** feature/bugfix 使用 RED 行为证据；behavior-preserving-refactor 先记录 GREEN characterization baseline，再用依赖边界检查表达目标结构。
4. **Skill 只做流程导航。** 核心步骤保留在精简的 `SKILL.md`，SDIE、仓库地图和测试策略按需加载 references；模板只存在于 schema。
5. **真实 change 作为前向测试。** `isolate-mailer-sender` 必须使用新模板生成资产并完成实现，静态验证不能替代该试点。

## Compatibility

| Surface | Before | After | Compatibility |
| --- | --- | --- | --- |
| Artifact IDs | 10 个 sdie-driven artifacts | 不变 | 完全保持 |
| Apply gate | `tasks` + `verification` | 不变 | 完全保持 |
| Existing changes | 可继续解析 | 无需回填新字段 | 完全保持 |
| Skill planning files | OpenSpec + `tasks/*` | 仅 OpenSpec | 有意移除重复体系 |
| APL contract | page-oriented | 支持 page/package/workflow | 向后兼容 |

## Risks / Trade-offs

- [模板字段增加认知负担] → 简单 change 可明确写 N/A，Skill 只在重构类型加载详细指南。
- [未跟踪 Skill 可能包含用户有价值内容] → 逐项迁移有效规则，只删除明确冲突的模板资产。
- [静态 Skill validation 覆盖有限] → 以 Mailer change 做端到端前向验证。

## Test Strategy

- Schema: `openspec schema validate sdie-driven` 与 change validation。
- Skill: `quick_validate.py`、metadata 一致性、旧路径与个人路径的 `rg` 检查。
- Compatibility: 重新读取已完成的 `search-repository-tags` status，确认 artifact graph 不变。
- Forward test: 创建 `isolate-mailer-sender` 并检查其 proposal、contract、plan 和 verification 使用新语义。

## Migration / Rollback

先修改 schema/templates/guides，再更新 Skill 和 metadata，最后用新 change 验证。出现兼容问题时回退模板字段和 Skill 指令即可；没有运行时、数据或部署迁移。

## Open Questions

无。Mailer 试点范围和严格行为保持约束已由用户确认。
