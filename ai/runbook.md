# 框架构建与验证

[知识库](README.md) · [按任务选测试](README.md#按任务选择入口) · [生成器操作](context/tools.md)

## 本机复核

2026-12-31 在 macOS arm64、Go 1.24.0、依赖已缓存的环境通过下列命令。从 Hexas 根目录执行。`-o /dev/null` 仅在本机验证可执行文件链接，不安装工具。

```sh
go version
go build -mod=readonly ./...
go test -mod=readonly ./core/logx -run '^TestField$'
(
  cd tools/goctl
  go build -mod=readonly -o /dev/null .
  go test -mod=readonly ./util/stringx
  GOWORK=off go build -mod=readonly -o /dev/null .
  GOWORK=off go test -mod=readonly ./util/stringx
)
git diff --check
```

工作区模式使用当前源码，`GOWORK=off` 验证独立依赖解析。框架由业务服务导入，没有统一的业务进程启动或站点部署命令。[版本策略](framework-lineage.md) · [工作区定义](../go.work)

## 完整验证矩阵

以下为改动对应模块时的验证要求，本次文档整理未验证全量、竞态、平台矩阵和工具安装。CI 实际执行范围见 [Go 工作流](../.github/workflows/go.yml)。main 仅改指定说明文档、AI 文档或技能文本时跳过 Go 构建。Go 与 reviewdog 的重复自动检查分别取消旧运行，PR 路径与 CodeQL 扫描范围保持原样。下列各组从仓库根目录单独开始。

文档和 AI 资产：

```bash
git diff --check
```

根 module：

```bash
go test ./...
go vet ./...
```

按影响面选取窄范围用例。最后一行用日志包演示受影响包的竞态测试。

```bash
go test ./core/stores/redis/...
go test ./core/stores/mon/... ./core/stores/monc/...
go test ./core/discov/... ./zrpc/...
go test ./rest/...
go test -race ./core/logx/...
```

`goctl` 独立 module：

```bash
cd tools/goctl
go test ./...
go vet ./...
```

部分测试会监听本机临时端口，并可能需要 `protoc`、`protoc-gen-go` 和 `protoc-gen-go-grpc`。环境不满足时运行可执行的窄范围验证并明确缺口。

高风险改动按影响面补充 race 测试：

```bash
go test -race ./core/stores/redis/...
go test -race ./core/stores/mon/... ./core/stores/monc/...
go test -race ./core/discov/... ./zrpc/...
go test -race ./rest/...
```

`goctl/rpc/generator` 测试需要上述三个 protobuf 工具。多个根模块测试会监听回环端口，用于 miniredis、etcd mock、HTTP 和 gRPC 测试服务。
