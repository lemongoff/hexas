# 当前状态

[知识库](README.md) · 核对日期 2026-12-31

- [v0.3.0](../docs/releases/v0.3.0.md) 是本地已有的框架发布标签。工作树源码另含 `Warning`、`Necessary` 日志等级，见[日志契约](../docs/framework-defaults.md#日志)和[对应测试](../core/logx/logs_test.go)。判断调用方能力时按其实际版本检查。
- [初始审计](../docs/audits/2026-08-31-initial-framework-audit.md)第 3.1 节记录处置结果，第 4 节保留原始证据。不要把第 4 节每个问题当作当前故障。
- 待单独处理的是[SQL 扫描超时用例](../docs/audits/2026-12-30-sqlx-scan-timeout.md)。下一步按该记录控制读取与取消的先后顺序。仅凭偶发失败不能判断运行时是否忽略取消。
- 本机已复核两个 Go 模块的编译和定向测试，精确范围见[执行手册](runbook.md)。
