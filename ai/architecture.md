# 模块如何协作

[知识库](README.md) · [职责与编辑边界](project-overview.md) · [专题索引](../docs/README.md)

## 从配置到请求

业务进程从显式默认值与配置源构造服务配置。配置加载由独立的 `hexas-config` 模块提供。`go.work` 只列本框架和 goctl，并未纳入相邻目录的配置库。因此在同一磁盘修改配置库后，要先核对调用方实际解析的版本。[依赖](../go.mod) · [工作区](../go.work) · [配置边界](../docs/configuration.md)

| 入口 | 跟踪路径 | 容易遗漏的影响 |
| --- | --- | --- |
| [REST 服务](../rest/server.go) | 应用注册路由，REST 引擎绑定中间件和处理函数 | 重建路由时检查权限元数据和编码方式。见 [REST 约定](context/patterns.md) |
| [RPC 服务](../zrpc/server.go) | 注册服务，结合 [服务发现](../core/discov/) 将实例纳入客户端选择 | 显式指定实例与一般负载均衡的下线行为分别验证。见[实例路由](../docs/rpc-instance-routing.md) |
| [服务组](../core/service/servicegroup.go) | 业务进程组织各服务的启动与停止 | 测试退出和清理逻辑时要覆盖只承担停止动作的服务 |
| [生成器](../tools/goctl/goctl.go) | 独立模块生成业务工程，生成结果再引用框架 | 模板与消费方上下文都会影响结果。检查[工具和模块识别](context/tools.md)及[独立依赖](../tools/goctl/go.mod) |

## 如何判断影响范围

先确认问题属于框架运行时、生成器、生成产物还是调用方配置。根模块测试不能覆盖嵌套模块。修改配置语义时，分别核对默认构造、校验、模板和生成结果。变更日志级别或路由协议时要评估配置值与混合部署的影响，详见[运行时默认值](../docs/framework-defaults.md)和[发布说明](../docs/releases/v0.3.0.md)。
