# Hexas 知识库与任务入口

本目录只维护 Hexas 自身的项目事实和协作约束。官方 go-zero 的通用资料可作为参考，但不能覆盖本仓库的硬分支边界、已有定制和审计结论。

## 阅读顺序

按照[协作入口](../AGENTS.md)的顺序阅读。进入本索引后先看[当前状态](status.md)。整个 FF 工作区共用[知识库维护规则](../../../Analysis/FF-AnalysisSkill/KNOWLEDGE_BASE_RULES.md)，新增主题时同步索引。独立检出时以下仓内链接仍可使用。

| 文档 | 何时读 |
| --- | --- |
| [项目概览](project-overview.md) | 首次接手时确认模块、已有定制与编辑边界 |
| [来源与版本](framework-lineage.md) | 判断固定基线、上游差异与独立模块约束 |
| [协作流程](context/00-instructions.md) | 确定任务对象和修改前检查顺序 |
| [知识路由](skills/zero-skills/SKILL.md) | 需要调用方示例时按本页分层进入固定上游资料 |
| [初始审计](../docs/audits/2026-08-31-initial-framework-audit.md) | 改动高风险区域前，先对照第 3.1 节的处置说明，再读初始发现 |
| [模块如何协作](architecture.md) | 追踪进程启动、请求路由、服务发现和生成器依赖 |
| [执行手册](runbook.md) | 选择已验证的离线命令或准备全量门禁 |
| [框架协作细则](conventions.md) | 按改动面核对编辑、验证与交付要求 |
| [框架约定](context/patterns.md) | 核对变更涉及的领域约束 |
| [工作流](context/workflows.md) | 规划框架、生成器或审计类变更 |
| [生成工具](context/tools.md) | 选择 goctl 版本、工作目录和生成范围 |
| [工作流来源](context/UPSTREAM.md) | 核对工作流层引入范围和调整记录 |
| [技能来源](skills/zero-skills/UPSTREAM.md) | 核对知识层来源和许可 |
| [技术专题索引](../docs/README.md) | 查配置、默认值、实例路由、发布说明与审计记录 |

## 按任务选择入口

下表为针对具体变更的验证要求，执行范围与未验证项见[执行手册](runbook.md)。

| 任务 | 必读内容 | 最小验证 |
| --- | --- | --- |
| Redis、缓存、异步落盘 | 初始审计 A-01 至 A-04 | `go test ./core/stores/cache/... ./core/stores/redis/... ./core/stores/mon/... ./core/stores/monc/...` |
| etcd、RPC、服务发现 | 初始审计 A-05、A-10 | `go test ./core/discov/... ./zrpc/...` |
| REST、权限、protobuf | 初始审计 A-06、A-07 | `go test ./rest/...` |
| 日志 | 初始审计 A-08 | `go test ./core/logx/...` |
| goctl、模板、生成器 | `context/tools.md`、初始审计 A-09、zero-skills goctl 参考 | 在 `tools/goctl` 内运行 `go test ./...` |
| 业务服务示例、API/RPC 用法 | `skills/zero-skills/SKILL.md` 及其对应上游参考 | 使用本地 goctl，在隔离目录构建和测试 |
| 文档或 AI 入口 | 本文件、`AGENTS.md` | `git diff --check` |
| 上游同步或版本升级 | `framework-lineage.md` 全文 | 必须单独制定差异审计和全量验证计划 |

## 两层 AI 资产

- `context/` 是工作流层，回答“当前仓库应该怎样做”。其内容基于 `zeromicro/ai-context@bc525eedc924fe53b5d26f27e41595cfdb347477` 重写。
- `skills/zero-skills/` 是知识层，回答具体 REST、RPC、数据库、弹性治理和 goctl 问题。通用参考固定自 `zeromicro/zero-skills@943a13c5d82cbd3d8f896134ea6b34182bb4c32f`。
- 两者都以普通文件快照纳入仓库，不使用 submodule，不自动更新。
- 上游参考面向使用 go-zero 的业务服务，只有项目入口明确路由时才按需读取，不能覆盖 Hexas 规则。

## 维护原则

- 只记录已由代码、Git 元数据或实际命令确认的事实。
- 推测必须标为“待验证”，不能写成既定契约。
- 审计文档记录问题不等于授权修复。
- 获得专项改造授权后，审计中的旧行为只作为证据，不是必须保留的契约；可以选择修复、重构、替换或删除。
- 重新设计前先明确目标契约，并评估 Hexas 调用方、存量数据、配置、部署切换和回滚；只有用户明确要求时才保留旧行为兼容。
- 运行时契约变化必须同步更新项目概览、来源说明或对应审计状态。
- 不将官方 go-zero 的“兼容性”默认带入 Hexas；本仓库按独立框架演进。
- 更新 `context/` 或 `skills/zero-skills/` 的上游内容时固定新 commit，记录选择范围并重新审计项目覆盖规则。
