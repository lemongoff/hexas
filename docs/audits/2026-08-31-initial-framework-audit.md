# Hexas 初始框架基线审计

日期：2026-08-31
状态：专项处置完成；初始发现作为历史证据保留，最终设计见 3.1 节

## 1. 审计范围

本审计用于固定 Hexas 初始导入基线中的已有定制和遗留风险，不代表已经完成专项设计或生产验收。

比较范围：

- 当前版本：Hexas 初始游戏化框架工作树
- 官方基线：`zeromicro/go-zero v1.10.3@925f8a2bcc159eaf3b1da0f5fc695beac26e15ff`
- 差异规模：47 个文件，约 1278 行新增、169 行删除
- 审计方式：Git 历史与 diff 对照、关键路径静态检查、根 module 与 goctl 独立 module 测试

本文第 4 节保留初始导入时的原始发现，用于解释改造动机；这些描述不再代表当前实现状态。

### 1.1 遗留问题处置原则

- 审计描述的是初始代码现状、风险和反例，不把遗留结构或行为确立为兼容契约。
- 获得专项改造授权后，每个问题都可以选择局部修复、整体重构、替换实现或删除能力，不要求沿用当前代码路径。
- 高风险项应先定义目标契约、一致性或安全边界和失败模型，再设计实现与测试；不要默认在现有错误分支上叠加补丁。
- 不要求兼容官方后续版本，也不默认兼容遗留定制。只有用户明确要求时才为旧行为增加过渡层。
- 涉及 Hexas 已有调用方、存量数据、配置或部署时，重新设计仍需给出影响评估、迁移或切换方案、验收测试和回滚路径。
- 完成专项处理后更新对应审计项状态，记录最终选择、被替换或删除的能力及验证证据。

## 2. 风险等级

- **高**：可能导致数据丢失、持久化错误、服务不可用、安全边界失效或生产迁移失败。
- **中**：可能造成语义不一致、并发问题、观测缺失、资源泄漏或调用方构建/行为变化。
- **低**：主要是可维护性、命名、文档或局部测试完整性问题。

## 3. 审计结论摘要

| 编号 | 等级 | 区域 | 结论 |
| --- | --- | --- | --- |
| A-01 | 高 | Mongo 脏数据落盘 | 已关闭：删除未被业务使用且无法证明一致性的异步脏写链路 |
| A-02 | 高 | Mongo 脏数据落盘 | 已关闭：随脏写 worker 一并删除，不保留不安全生命周期契约 |
| A-03 | 高 | Redis prefix/Lua | 已关闭：补齐复合命令和 Streams 前缀；Cluster 多 key 强制共享 hash tag |
| A-04 | 中 | Mongo Database | 已关闭：Database 独占 client，collection cache 加锁并显式返回索引冲突 |
| A-05 | 高 | etcd/zRPC | 已关闭：保持 JSON-only，隔离坏值和空地址并继续构造其余节点 |
| A-06 | 高 | REST 权限 | 已关闭：Route helper 复制完整结构并保留 `Permissions` |
| A-07 | 中 | REST protobuf | 已关闭：补齐 protobuf error/write API、8 MiB 限制、content-type 和错误链 |
| A-08 | 中 | logx | 已关闭：BI 改为可选 writer 能力并进入标准日志字段、脱敏和截断路径 |
| A-09 | 中 | goctl | 已关闭：根 `go.work` 绑定本地 module，版本更新为 `1.10.4-hexas`，module path 随项目迁移 |
| A-10 | 中 | 默认行为 | 已关闭：配置改为显式默认构造与 Validate，并由独立 hexas-config 管理加载和快照 |
| A-11 | 中 | 测试覆盖 | 已关闭：新增关键失败、元数据、前缀、Cluster、并发与 BI 回归测试 |
| A-12 | 高 | GitHub workflow | 已关闭：CI 对齐 `main` 和双 module，删除上游 goctl 发布/版本任务及 gomod 自动升级 |
| A-13 | 低 | 基线格式 | 已接受：CI 只检查本次变更行，不批量改写导入快照 |

### 3.1 最终设计与迁移结论

- Mongo 持久化采用同步写入并在成功后失效缓存；删除 `ModelDirtyWorker`、`SetWithDirtyCtx`、脏标记 Lua 和 `UpdateOneWithCacheDirty`。仓库内没有这些 API 的业务调用方，因此无需数据迁移；外部调用方必须改用 `UpdateOne` 等同步路径。
- `Database` 不再借用全局共享 client：每个实例创建、持有并关闭自己的 client；collection lazy cache 使用互斥锁。`MustNewDatabase` 删除未使用的 collection 参数，未消费的 `DatabaseOptions` API 被删除，索引选项冲突直接返回错误。
- Redis 对公开 API 统一接收逻辑 key。`Keys`/`Scan` 自动限定前缀并返回去前缀的逻辑 key；复合 destination、MSET key、ZStore key 和 Stream key 均加前缀。Cluster 多 key 操作必须让所有 key 使用同一非空 `{hash-tag}`，否则返回 `ErrCrossSlot`。
- etcd 服务发现坚持 JSON-only 硬切换，不恢复旧纯地址格式兼容；单条损坏或空地址记录只被隔离，不再截断合法节点列表。
- REST Route 的元数据在 helper 组合中完整保留。Protobuf HTTP 使用 `application/pb`、8 MiB 请求上限和独立 success/error 写入入口。
- `logx.Writer` 不再强制实现 BI；实现 `BIWriter` 可选择独立路由，否则落到 Info。两条路径都使用 caller、全局字段、`channel=bi`、敏感值遮罩和内容截断。
- 根 module 已迁移为 `github.com/lemongoff/hexas`，goctl module 已迁移为 `github.com/lemongoff/hexas/tools/goctl`；旧路径只保留在官方基线、历史发现和第三方来源记录中，不提供 import 兼容层。
- goctl 通过根 `go.work` 使用当前框架源码，显示版本为 `1.10.4-hexas`；独立 module 固定依赖 Hexas `v0.1.0` 和 hexas-config `v1.0.0`，不再提交相对 `replace`。Hexas goctl 使用 `tools/goctl/v<version>` 多模块标签发布，不复用上游发布自动化，也不自动跟随 go-zero 后续版本。
- RPC、缓存和成功日志的默认值见 [`../framework-defaults.md`](../framework-defaults.md)。
- 配置加载已整体迁移到 `github.com/lemongoff/hexas-config`；删除 `core/conf`、`core/configcenter`、旧反射默认标签和兼容入口。Bootstrap 与 Runtime Config 分离，goctl 新项目使用 `config/base.yaml`。完整契约见 [`../configuration.md`](../configuration.md)。

回滚时应按条目独立回退代码和测试；不要恢复已删除的异步脏写链路。若必须重新引入异步持久化，应作为新设计完成 outbox/ack、幂等、崩溃恢复和真实故障注入验证。

## 4. 详细发现

[详细发现分册](2026-08-31-findings.md)保存各编号的原始证据。请先核对第 3.1 节，再按下列编号查阅。

- <a id="a-01脏数据失败后仍可能清除脏标记"></a>[A-01：脏数据失败后仍可能清除脏标记](2026-08-31-findings.md#a-01脏数据失败后仍可能清除脏标记)
- <a id="a-02脏数据-worker-的输入与生命周期不安全"></a>[A-02：脏数据 worker 的输入与生命周期不安全](2026-08-31-findings.md#a-02脏数据-worker-的输入与生命周期不安全)
- <a id="a-03redis-prefix-与-cluster-契约不完整"></a>[A-03：Redis prefix 与 Cluster 契约不完整](2026-08-31-findings.md#a-03redis-prefix-与-cluster-契约不完整)
- <a id="a-04mongo-database-并发与-client-所有权不明确"></a>[A-04：Mongo Database 并发与 client 所有权不明确](2026-08-31-findings.md#a-04mongo-database-并发与-client-所有权不明确)
- <a id="a-05etcd-注册格式是硬切换坏值会截断节点列表"></a>[A-05：etcd 注册格式是硬切换，坏值会截断节点列表](2026-08-31-findings.md#a-05etcd-注册格式是硬切换坏值会截断节点列表)
- <a id="a-06rest-route-helper-会丢失权限元数据"></a>[A-06：REST Route helper 会丢失权限元数据](2026-08-31-findings.md#a-06rest-route-helper-会丢失权限元数据)
- <a id="a-07protobuf-http-支持未闭环"></a>[A-07：protobuf HTTP 支持未闭环](2026-08-31-findings.md#a-07protobuf-http-支持未闭环)
- <a id="a-08日志接口和-bi-输出形成新的独立契约"></a>[A-08：日志接口和 BI 输出形成新的独立契约](2026-08-31-findings.md#a-08日志接口和-bi-输出形成新的独立契约)
- <a id="a-09goctl-与根框架不在同一依赖轨道已解决"></a>[A-09：goctl 与根框架不在同一依赖轨道（已解决）](2026-08-31-findings.md#a-09goctl-与根框架不在同一依赖轨道已解决)
- <a id="a-10已有默认行为变更缺少迁移契约"></a>[A-10：已有默认行为变更缺少迁移契约](2026-08-31-findings.md#a-10已有默认行为变更缺少迁移契约)
- <a id="a-11现有测试通过但未覆盖关键定制反例"></a>[A-11：现有测试通过但未覆盖关键定制反例](2026-08-31-findings.md#a-11现有测试通过但未覆盖关键定制反例)
- <a id="a-12复制的-github-workflow-仍假设上游仓库已关闭"></a>[A-12：复制的 GitHub workflow 仍假设上游仓库（已关闭）](2026-08-31-findings.md#a-12复制的-github-workflow-仍假设上游仓库已关闭)
- <a id="a-13导入快照含既有空白格式告警"></a>[A-13：导入快照含既有空白格式告警](2026-08-31-findings.md#a-13导入快照含既有空白格式告警)

## 5. 已有定制与待评估能力清单

初始基线包含以下主要定制。它们用于定位影响面，不表示后续必须保留；专项设计应逐项决定保留并修复、重构、替换或删除：

- `core/discov`：发布地址与 `ServerName` JSON 编解码。
- `core/logx`：`LogFields`、格式化日志字段、BI 输出、HTTP/RPC 日志级别。
- `core/service`：`WithStop`。
- `core/stores/cache`：一天默认 TTL、`SetWithDirtyCtx`。
- `core/stores/mon`：Database/Index 封装、Mongo 日志调整。
- `core/stores/monc`：dirty worker 和 cache dirty 更新入口。
- `core/stores/redis`：prefix、GetOrSet/CAS/CompareAndDel/ZCompareHigher、dirty Lua、`CmdResult`。
- `rest`：权限字段、protobuf 请求响应、GET/POST helper、中间件顺序和日志级别。
- `zrpc`：JSON 服务发现值、ServerName、五秒默认超时、Balancer 别名和公开 ClientOptions/Acceptable。

## 6. 重新设计优先级

本节仅给出未来专项排序，不在基线导入阶段实施。每个专项开始时先输出目标契约和“保留修复 / 重构 / 替换 / 删除”决策：

1. 重新定义异步持久化一致性模型与 Redis key/Cluster 边界，处理 A-01、A-02、A-03；现有 dirty worker 和 Lua 可以整体替换。
2. 重新定义授权元数据与服务发现异常隔离契约，处理 A-05、A-06；不以保持现有 helper 或编码结构为目标。
3. 明确 Mongo client 所有权、collection 生命周期和并发模型，处理 A-04；必要时替换当前 Database 封装。
4. 治理 CI、Dependabot 和发布触发条件，处理 A-12，避免主分支无闸门或误发布。
5. 定义 protobuf、日志和配置目标契约，处理 A-07、A-08、A-10；无实际消费方的能力可以删除。
6. 决定 goctl 是否进入 Hexas 发布轨道，处理 A-09；不需要时可从框架发布范围移除。
7. 每个专项都以 A-11 中的反例和目标契约测试作为完成条件，并同步关闭、替换或拆分对应审计项。

## 7. 本次验证记录

环境：macOS arm64，Go `1.24.0`。

已执行：

```bash
go test ./...
```

结果：根 module 全部通过。测试需要本机回环监听权限。

已执行：

```bash
cd tools/goctl
go test ./...
```

结果：在隔离的临时 GOPATH/GOBIN 中补齐 `protoc-gen-go` 和 `protoc-gen-go-grpc` 后全部通过。首轮因测试尝试向只读 Go toolchain bin 安装插件而失败，属于环境路径问题；重跑已验证通过。

静态检查与文档检查：

```bash
go vet ./...
cd tools/goctl && go vet ./...
git diff --check
git diff HEAD --check
```

结果：

- 根 module `go vet ./...` 通过。
- `tools/goctl` 的 `go vet ./...` 未通过：`migrate/cancel.go` 把无缓冲 `os.Signal` channel 传给 `signal.Notify`；`test/test.go` 有 2 处不可达代码。这些属于本次复制基线的遗留静态检查问题，按本轮边界仅记录、不修改。
- 本轮新增或重写的项目文档未发现尾随空白，当前未暂存文档差异的 `git diff --check` 通过。
- 完整导入基线的 `git diff HEAD --check` 未通过，均为来源快照已有的空白格式告警，详见 A-13；本轮未批量修改。
- 逐文件比对导入源的 1387 个 tracked files：除有意重写的 `readme.md`（在大小写不敏感文件系统上对应本仓库 `README.md`）和 `.github/copilot-instructions.md` 外，内容差异为 0；原英文 README 已保存为 `docs/upstream-readme.md`。

## 8. 回滚说明

本次没有修改上述运行时代码。若需要回滚本次导入，应整体撤销初始框架工作树并恢复 Hexas 导入前的初始提交；不要逐项回滚审计中列出的既有定制，因为它们属于初始基线本身。
