package logx

import (
	"errors"

	"github.com/lemongoff/hexas/core/syncx"
)

const (
	// DebugLevel logs everything.
	DebugLevel uint32 = iota
	// InfoLevel suppresses debug logs.
	InfoLevel
	// WarningLevel suppresses debug and info logs.
	WarningLevel
	// ErrorLevel includes errors, slow calls, stacks, necessary and severe logs.
	ErrorLevel
	// NecessaryLevel includes necessary and severe logs.
	NecessaryLevel
	// SevereLevel only logs severe messages.
	SevereLevel
	// disableLevel doesn't log any messages
	disableLevel = 0xff
)

const (
	jsonEncodingType = iota
	plainEncodingType
)

const (
	plainEncoding    = "plain"
	plainEncodingSep = '\t'
	sizeRotationRule = "size"

	accessFilename = "access.log"
	errorFilename  = "error.log"
	severeFilename = "severe.log"
	slowFilename   = "slow.log"
	statFilename   = "stat.log"

	fileMode   = "file"
	volumeMode = "volume"

	levelAlert     = "alert"
	levelInfo      = "info"
	levelWarning   = "warning"
	levelError     = "error"
	levelNecessary = "necessary"
	levelSevere    = "severe"
	levelFatal     = "fatal"
	levelSlow      = "slow"
	levelStat      = "stat"
	levelDebug     = "debug"

	backupFileDelimiter = "-"
	nilAngleString      = "<nil>"
	flags               = 0x0
)

const (
	defaultCallerKey    = "caller"
	defaultContentKey   = "content"
	defaultDurationKey  = "duration"
	defaultLevelKey     = "level"
	defaultSpanKey      = "span"
	defaultTimestampKey = "@timestamp"
	defaultTraceKey     = "trace"
	defaultTruncatedKey = "truncated"
)

var (
	// ErrLogPathNotSet is an error that indicates the log path is not set.
	ErrLogPathNotSet = errors.New("log path must be set")
	// ErrLogServiceNameNotSet is an error that indicates that the service name is not set.
	ErrLogServiceNameNotSet = errors.New("log service name must be set")
	// ExitOnFatal defines whether to exit on fatal errors, defined here to make it easier to test.
	ExitOnFatal = syncx.ForAtomicBool(true)

	truncatedField = Field(truncatedKey, true)
)

var (
	callerKey    = defaultCallerKey
	contentKey   = defaultContentKey
	durationKey  = defaultDurationKey
	levelKey     = defaultLevelKey
	spanKey      = defaultSpanKey
	timestampKey = defaultTimestampKey
	traceKey     = defaultTraceKey
	truncatedKey = defaultTruncatedKey
)
