# Hexas

Hexas 是面向游戏服务场景维护的 go-zero 内部分支。仓库以
[`github.com/zeromicro/go-zero`](https://github.com/zeromicro/go-zero) `v1.10.3`
为代码基线，保留当前工作树中已有的日志、Redis、MongoDB、服务发现、REST 和 RPC 定制，作为后续游戏化框架改造的代码基础。

这些遗留定制用于说明现状，不构成必须兼容或原样保留的约束。后续专项可以根据 Hexas 的目标契约重新设计、替换或删除。

## 基线

| 项目 | 固定值 |
| --- | --- |
| 代码基线 | `github.com/zeromicro/go-zero v1.10.3` |
| 基线提交 | `925f8a2bcc159eaf3b1da0f5fc695beac26e15ff` |
| Go module | `github.com/lemongoff/hexas` |
| 配置 module | `github.com/lemongoff/hexas-config` |
| Go 版本 | `1.24.0` |
| 发布说明 | [`v0.3.0`](docs/releases/v0.3.0.md) · [工作树状态](ai/status.md) |

项目 module 和 import path 已切换为 `github.com/lemongoff/hexas`。`github.com/zeromicro/go-zero` 仅表示固定的官方代码基线；Hexas 从当前基线起按独立硬分支维护，不承诺继续兼容官方后续版本、API、配置语义或运行时行为，也不默认继续合并上游。已有调用方需要同步更新 import path 和 `go.mod` 依赖，不能依赖自动兼容或 fallback。

完整来源关系和版本策略见 [ai/framework-lineage.md](ai/framework-lineage.md)。

## 文档入口

- [协作规则](AGENTS.md)与[知识库索引](ai/README.md)列出接手顺序和按任务选读的专题。
- [当前状态](ai/status.md)区分发布标签、工作树源码与待复核的测试。
- [技术专题](docs/README.md)按配置、实例路由、发布与审计分组。

## 主要目录

见[项目概览](ai/project-overview.md)和[请求流与模块边界](ai/architecture.md)。

## 验证

[执行手册](ai/runbook.md)分别列出框架与 `tools/goctl` 的快速验证和完整矩阵。

## 许可证

框架代码沿用 [MIT License](LICENSE)。[社区行为准则](code-of-conduct.md) 是基于 Contributor Covenant 2.1 改编的 `CC-BY-4.0` 材料。上游来源、固定提交、修改范围和许可文本见 [Third-Party Notices](THIRD_PARTY_NOTICES.md) 与 [`LICENSES/`](LICENSES/)。
