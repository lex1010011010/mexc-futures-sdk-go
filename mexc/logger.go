package mexc

import (
	"fmt"
	"log"
	"strings"
	"time"
)

type LogLevel int

const (
	LogSilent LogLevel = iota
	LogError
	LogWarn
	LogInfo
	LogDebug
)

func (l LogLevel) String() string {
	switch l {
	case LogSilent:
		return "SILENT"
	case LogError:
		return "ERROR"
	case LogWarn:
		return "WARN"
	case LogInfo:
		return "INFO"
	case LogDebug:
		return "DEBUG"
	default:
		return fmt.Sprintf("LEVEL_%d", int(l))
	}
}

type Logger struct {
	level LogLevel
}

func NewLogger(level any) *Logger {
	switch v := level.(type) {
	case LogLevel:
		return &Logger{level: v}
	case int:
		return &Logger{level: LogLevel(v)}
	case string:
		if lv, ok := ParseLogLevel(v); ok {
			return &Logger{level: lv}
		}
	}
	return &Logger{level: LogWarn}
}

func ParseLogLevel(s string) (LogLevel, bool) {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "SILENT":
		return LogSilent, true
	case "ERROR":
		return LogError, true
	case "WARN":
		return LogWarn, true
	case "INFO":
		return LogInfo, true
	case "DEBUG":
		return LogDebug, true
	default:
		return LogWarn, false
	}
}

func (l *Logger) GetLevel() LogLevel {
	return l.level
}

func (l *Logger) IsDebugEnabled() bool {
	return l.level >= LogDebug
}

func (l *Logger) log(level LogLevel, args ...any) {
	if l.level >= level {
		ts := time.Now().UTC().Format(time.RFC3339)
		msg := fmt.Sprint(args...)
		log.Printf("%s [%s] %s", ts, level.String(), msg)
	}
}

func (l *Logger) Debug(args ...any) {
	l.log(LogDebug, args...)
}

func (l *Logger) Info(args ...any) {
	l.log(LogInfo, args...)
}

func (l *Logger) Warn(args ...any) {
	l.log(LogWarn, args...)
}

func (l *Logger) Error(args ...any) {
	l.log(LogError, args...)
}
