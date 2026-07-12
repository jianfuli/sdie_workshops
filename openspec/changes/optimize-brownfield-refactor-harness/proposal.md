## Why

当前 `sdie-driven` OpenSpec 流程与 `sdie-harness-loop` Skill 同时维护两套规划资产，并且现有流程没有区分功能开发与行为保持重构，容易导致棕地改动中混入行为变化、遗漏基线测试或产生不可移植的验证命令。需要把局部重构约束收敛到唯一的 OpenSpec schema，并通过真实试点验证 Harness 可执行。

## Change Type

`feature`

## What Changes

- 为 change 增加 `feature`、`bugfix`、`behavior-preserving-refactor` 分类及相应交付约束。
- 扩展 `sdie-driven` 模板，使行为基线、保留行为、依赖边界、兼容性和回滚策略成为可审查资产。
- 新增棕地局部重构指南，并更新仓库级工作入口。
- 将 `sdie-harness-loop` 收敛到 `openspec/changes/<change-id>/`，删除旧 `tasks/*` 模板体系和个人环境路径。
- 使用后续 `isolate-mailer-sender` change 对更新后的 Harness 做前向验证。

## Preserved Behaviors

- 已有 `sdie-driven` change 的 artifact ID、依赖顺序和 apply gate 保持兼容。
- `proposal`、`specs`、`design`、`tasks` 四个 OpenSpec 官方 artifact 不改名、不删除。
- 本 change 不修改 Gitea 运行时、HTTP、数据库、模板或前端行为。

## Non-Goals

- 不创建第二个 brownfield workflow Skill。
- 不在本 change 中拆分 Mailer 或替换 gomail。
- 不要求所有历史 change 回填新增模板字段。

## Capabilities

### New Capabilities

- `brownfield-refactoring-harness`: 规定行为保持重构的规格、设计、实施和验证闭环。

### Modified Capabilities

- 无。

## Impact

- `openspec/schemas/sdie-driven/` 的 schema 指令与模板。
- `openspec/guides/`、根目录 `AGENTS.md` 和 OpenSpec 配置规则。
- `.codex/skills/sdie-harness-loop/` 的 Skill、参考资料和 UI metadata。
- 不影响生产依赖、构建产物和运行时接口。
