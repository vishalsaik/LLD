// Package builder assembles a Handler chain from an ordered list of
// (level, formatter, appender) triples.
package builder

import (
	"lld/logger-system/appender"
	"lld/logger-system/formatter"
	"lld/logger-system/handler"
	"lld/logger-system/level"
)

/*
★ Builder Pattern ────────────────────────────────────────────────────────
A logging pipeline is a variable-length, ordered list of
(level, formatter, appender) triples that need their next-pointers wired
together afterward. A constructor taking all of that positionally —
NewLogger(DEBUG, fmt1, app1, ERROR, fmt2, app2, ...) — would be unreadable
and easy to get the order wrong in. LoggerBuilder accumulates handlers one
AddHandler call at a time and only links them together in Build(), so a
half-wired chain is never observable to a caller.
───────────────────────────────────────────────────────────────────────────
*/
type LoggerBuilder struct {
	handlers []handler.Handler
}

func NewLoggerBuilder() *LoggerBuilder {
	return &LoggerBuilder{}
}

func (b *LoggerBuilder) AddHandler(l level.LogLevel, f formatter.Formatter, a appender.Appender) *LoggerBuilder {
	b.handlers = append(b.handlers, handler.NewLevelHandler(l, f, a))
	return b
}

func (b *LoggerBuilder) Build() handler.Handler {
	if len(b.handlers) == 0 {
		return nil
	}
	for i := 0; i < len(b.handlers)-1; i++ {
		b.handlers[i].SetNext(b.handlers[i+1])
	}
	return b.handlers[0]
}
