# logx

## Configuration

`DefaultLogConf()` sets the minimum level to `info`, writes JSON to the console, and enables statistics. The default log path is `logs`, stack cooldown is 100 ms, and rotation is daily. Services set `Log.Level` in their [bootstrap configuration](../../docs/configuration.md). For standalone use, validate the configuration before the first call to `SetUp`.

```go
func setupLogging() error {
	conf := logx.DefaultLogConf()
	conf.Level = "warning"
	if err := conf.Validate(); err != nil {
		return err
	}
	return logx.SetUp(conf)
}
```

`SetUp` runs once per process. To change the threshold in a running process, use a named constant such as `logx.SetLevel(logx.WarningLevel)`.

## Levels and output

The minimum level is inclusive. The six lowercase configuration values, in ascending order, are `debug` (0), `info` (1), `warning` (2), `error` (3), `necessary` (4), and `severe` (5). At `error`, the logger skips warnings and still emits necessary events. At `necessary`, only necessary and severe messages pass the level filter. BI and statistics use the info threshold. Slow calls and error stacks use the error threshold.

Use `Warning` for a recoverable problem and `Necessary` for an important non-error event such as a completed ownership transfer. Both follow the level filter and `logx.Disable()`. Neither adds a stack trace, terminates the process, or guarantees synchronous persistence. `logx.Must(err)` retains its separate behavior of logging a non-nil error with a stack trace and exiting by default.

## Logging methods

`logx`, [`logx.Logger`](logger.go), and [`logc`](../logc/logs.go) support the same five forms for `Warning` and `Necessary` as for `Debug`, `Info`, `Error`, and `Slow`. The `logc` functions take a context as the first argument.

| Form | Warning | Necessary |
| --- | --- | --- |
| Message | `Warning` | `Necessary` |
| Formatted message, with optional trailing `*logx.LogFields` | `Warningf` | `Necessaryf` |
| Lazy value, evaluated only when enabled | `Warningfn` | `Necessaryfn` |
| Value | `Warningv` | `Necessaryv` |
| Message with structured fields | `Warningw` | `Necessaryw` |

```go
logx.Warningf("retrying operation, attempt %d", attempt)
logc.Warningw(ctx, "queue near capacity", logx.Field("pending", pending))
logger := logx.WithContext(ctx).WithFields(logx.Field("shard", shard))
logger.Necessaryw("ownership transferred", logx.Field("generation", generation))
```

In `console` mode, `Warning` and `Necessary` go to stdout. In `file` and `volume` modes both go to `access.log`. The built-in writers preserve the level names `warning` and `necessary` and apply the usual caller and global fields, `Sensitive` value masking, and string truncation. Contextual loggers include available trace, span, and context fields. Use `WithDuration` to include elapsed time.

## Upgrading callers and writers

1. Add the ten methods above to external `Logger` implementations and mocks. Custom [`Writer`](writer.go) implementations and mocks must add `Warning(v any, fields ...logx.LogField)` and `Necessary(v any, fields ...logx.LogField)`. Preserve the level and fields when forwarding each event.
2. Replace numeric arguments to `SetLevel` with named constants. Migrate stored thresholds by meaning before switching binaries. `ErrorLevel` moved from 2 to 3 and `SevereLevel` from 3 to 5. Existing string levels are unchanged.
3. Update collectors and alert rules to accept both new labels. Rebuild callers and verify filtering, fields, and destinations before using the new configuration values across the fleet. To roll back, restore previous string or numeric thresholds before redeploying the previous binary and adapters.

## Integrating with third-party logging libs

- zap
  - implementation: [https://github.com/zeromicro/zero-contrib/blob/main/logx/zapx/zap.go](https://github.com/zeromicro/zero-contrib/blob/main/logx/zapx/zap.go)
  - usage example: [https://github.com/zeromicro/zero-examples/blob/main/logx/zaplog/main.go](https://github.com/zeromicro/zero-examples/blob/main/logx/zaplog/main.go)
- logrus
  - implementation: [https://github.com/zeromicro/zero-contrib/blob/main/logx/logrusx/logrus.go](https://github.com/zeromicro/zero-contrib/blob/main/logx/logrusx/logrus.go)
  - usage example: [https://github.com/zeromicro/zero-examples/blob/main/logx/logrus/main.go](https://github.com/zeromicro/zero-examples/blob/main/logx/logrus/main.go)

For more libs, please implement and PR to [https://github.com/zeromicro/zero-contrib](https://github.com/zeromicro/zero-contrib)

## Write the logs to specific stores

`logx` defined two interfaces to let you customize `logx` to write logs into any stores.

- `logx.NewWriter(w io.Writer)`
- `logx.SetWriter(writer logx.Writer)`

For example, if we want to write the logs into kafka instead of console or files, we can do it like below:

```go
type KafkaWriter struct {
	Pusher *kq.Pusher
}

func NewKafkaWriter(pusher *kq.Pusher) *KafkaWriter {
	return &KafkaWriter{
		Pusher: pusher,
	}
}

func (w *KafkaWriter) Write(p []byte) (n int, err error) {
	// writing log with newlines, trim them.
	if err := w.Pusher.Push(strings.TrimSpace(string(p))); err != nil {
		return 0, err
	}

	return len(p), nil
}

func main() {
	pusher := kq.NewPusher([]string{"localhost:9092"}, "go-zero")
	defer pusher.Close()

	writer := logx.NewWriter(NewKafkaWriter(pusher))
	logx.SetWriter(writer)
  
	// more code
}
```

Complete code: [https://github.com/zeromicro/zero-examples/blob/main/logx/tokafka/main.go](https://github.com/zeromicro/zero-examples/blob/main/logx/tokafka/main.go)

## Filtering sensitive fields

If we need to prevent the `password` fields from logging, we can do it like below:

```go
type (
	Message struct {
		Name     string
		Password string
		Message  string
	}

	SensitiveLogger struct {
		logx.Writer
	}
)

func NewSensitiveLogger(writer logx.Writer) *SensitiveLogger {
	return &SensitiveLogger{
		Writer: writer,
	}
}

func (l *SensitiveLogger) Info(msg any, fields ...logx.LogField) {
	if m, ok := msg.(Message); ok {
		l.Writer.Info(Message{
			Name:     m.Name,
			Password: "******",
			Message:  m.Message,
		}, fields...)
	} else {
		l.Writer.Info(msg, fields...)
	}
}

func main() {
	// setup logx to make sure originalWriter not nil,
	// the injected writer is only for filtering, like a middleware.

	originalWriter := logx.Reset()
	writer := NewSensitiveLogger(originalWriter)
	logx.SetWriter(writer)

	logx.Infov(Message{
		Name:     "foo",
		Password: "shouldNotAppear",
		Message:  "bar",
	})
  
	// more code
}
```

Complete code: [https://github.com/zeromicro/zero-examples/blob/main/logx/filterfields/main.go](https://github.com/zeromicro/zero-examples/blob/main/logx/filterfields/main.go)

## More examples

[https://github.com/zeromicro/zero-examples/tree/main/logx](https://github.com/zeromicro/zero-examples/tree/main/logx)

## Give a Star! ⭐

If you like or are using this project to learn or start your solution, please give it a star. Thanks!
