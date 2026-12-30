# SQL 扫描超时测试偶发失败

2026-12-30，macOS arm64，Go 1.24.0。状态为已复现，待单独处理。

[`TestQueryRowsScanTimeout`](../../core/stores/sqlx/stmt_test.go#L294) 为 10,000 行模拟数据设置 2 毫秒超时，并要求查询返回 `context.DeadlineExceeded`。第 307 行偶尔收到 `nil`，导致根模块测试失败。测试没有控制扫描与超时的先后顺序，现有证据无法证明运行时忽略了取消信号。

使用 `go test ./core/stores/sqlx -run '^TestQueryRowsScanTimeout$' -count=20 -v` 独立验证。未修改的 `c7e1bf6` 基线失败 6 次，新增日志级别的工作树失败 5 次。根模块全量测试重跑通过。

建议先在测试中控制行读取进度，确认扫描已经开始后再触发上下文取消，分别验证正常完成和超时返回。若可控场景仍失败，再检查查询和扫描的错误传递。本轮未修改 SQL 实现或测试。
