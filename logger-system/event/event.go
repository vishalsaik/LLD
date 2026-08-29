// Package event defines the unit of work that flows through a logging
// pipeline: one LogEvent per log call.
package event

import (
	"time"

	"lld/logger-system/level"
)

// LogEvent is the immutable unit of work that travels down the handler
// chain — built once per log call, read by every handler and formatter
// that looks at it, never mutated after construction.
type LogEvent struct {
	Level     level.LogLevel
	Message   string
	Timestamp time.Time
}

func NewLogEvent(l level.LogLevel, message string) LogEvent {
	return LogEvent{Level: l, Message: message, Timestamp: time.Now()}
}
