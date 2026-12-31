# AGENTS.md

本文件是 Hexas 的 AI 协作与默认开发流程入口。仓库是面向游戏服务场景维护的 go-zero 独立硬分支，不是 LemonGo 业务服务仓库，也不是 `zeromicro/go-zero` 的兼容镜像。

如果文档与代码、脚本、配置或 CI 行为不一致，以可执行内容为准，并在相关改动中同步修正文档。

现有 [ai/README.md](ai/README.md) 是知识库索引。按第 2 节顺序进入索引后，先看[状态](ai/status.md)，再选主题。任务结束核对受影响的文档与索引，参照[工作区维护规则](../../Analysis/FF-AnalysisSkill/KNOWLEDGE_BASE_RULES.md)。

[模块编辑边界、工程约定、验证与交付要求](ai/conventions.md)是本入口的组成部分。开发前按任务阅读对应章节，原有约束和验证要求同样适用。

## 1. 强制工作流

- 先列计划，得到确认后再修改；紧急小修也要先说明涉及文件和验证方式。
- 修改前读取相关实现、测试、配置、生成入口和本文列出的专项文档。
- 优先复用已有模块、接口、测试工具和脚本，不增加平行实现。
- 不确定时明确说明证据、假设和风险，不猜测。
- 中途需要改变已确认范围时，先报告并确认。
- 计划外问题只记录或报告，不顺手扩大改动。
- 未运行验证不算完成；无法验证时必须说明原因、影响和风险。
- 未经明确要求，不执行 `git commit`、`git tag` 或 `git push`。

## 2. 必读入口

开始工作时按顺序读取：

1. `AGENTS.md`：仓库级强制规则。
2. `ai/README.md`：AI 文档索引与任务路由。
3. `ai/project-overview.md`：目录职责、定制区域、编辑边界和验证入口。
4. `ai/framework-lineage.md`：基线提交、module path 和不兼容策略。
5. `ai/context/00-instructions.md`：适配本仓库的 AI 工作流与决策树。
6. `ai/skills/zero-skills/SKILL.md`：go-zero 知识路由；只按任务读取需要的参考。
7. `docs/audits/2026-08-31-initial-framework-audit.md`：初始风险记录和第 3.1 节处置结果。

修改审计中列出的高风险区域前，必须先阅读对应条目。审计条目不是自动授权的修复清单；用户只要求审计或范围未包含修复时，不得修改运行时行为。

获得专项改造授权后，审计记录只作为问题证据和设计输入，不构成对遗留实现的兼容要求。可以根据目标契约选择局部修复、整体重构、替换实现或删除能力。

## 3. 仓库身份与版本边界

- 代码基线：`github.com/zeromicro/go-zero v1.10.3`，提交为 `925f8a2bcc159eaf3b1da0f5fc695beac26e15ff`。
- 当前工作树已经包含面向游戏服务场景的定制；这些定制属于 Hexas 初始基线，不按官方同版本行为推断。
- 根 module 为 `github.com/lemongoff/hexas`，Go 版本为 `1.24.0`。
- `tools/goctl` 是独立 module，module path 为 `github.com/lemongoff/hexas/tools/goctl`；根 `go.work` 负责仓库内联调，独立 module 固定依赖已发布的 Hexas 与 hexas-config 版本，不提交相对 `replace`。

`github.com/zeromicro/go-zero` 只用于标识固定的官方代码基线和历史来源，不再是 Hexas 的 module/import path。Hexas 不承诺兼容官方后续分支、版本、API、配置或行为；不得为了“上游兼容”主动加入兼容层、双实现、自动 fallback 或同步逻辑。

后续若要合并、挑选或对照官方改动，必须作为独立任务明确目标提交、冲突处理、行为差异和验证范围。
