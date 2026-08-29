// Package formatter turns a LogEvent into text — the Strategy axis of
// "what the output looks like," independent of where it goes.
package formatter

import (
	"fmt"

	"lld/logger-system/event"
)

/*
★ Strategy Pattern (formatting) ─────────────────────────────────────────
How a LogEvent becomes text is independent of where that text goes
(Appender) and whether a given handler even wants the event (chain
threshold). Formatter isolates "how it looks" behind one interface so any
handler can pair any formatter with any appender — plain text to the
console, JSON to a file — without either side knowing the other exists.
──────────────────────────────────────────────────────────────────────────
*/
type Formatter interface {
	Format(e event.LogEvent) string
}

// PlainFormatter renders "TIMESTAMP [LEVEL] message" — readable in a
// terminal, the default most logging frameworks ship with.
type PlainFormatter struct{}

func (PlainFormatter) Format(e event.LogEvent) string {
	return fmt.Sprintf("%s [%s] %s", e.Timestamp.Format("2006-01-02T15:04:05.000Z07:00"), e.Level, e.Message)
}

type JSONFormatter struct{}

// func (JSONFormatter) Format(e event.LogEvent) string {
// 	// return fmt.Sprintf()
// }

// TODO(you): implement JSONFormatter here.
//
// Same Formatter interface, one method:
//
//	func (JSONFormatter) Format(e event.LogEvent) string
//
// Render e as a single-line JSON object, e.g.
//
//	{"ts":"2026-08-15T10:04:12.000Z","level":"ERROR","msg":"..."}
//
// The real trade-off to think through while writing it: PlainFormatter is
// cheap and human-readable but not machine-parseable; JSON costs a bit
// more per line (proper escaping of quotes/newlines in msg, or just use
// encoding/json against a small struct) but is what you'd actually want
// feeding a log-aggregation pipeline. Wire it in by passing &JSONFormatter{}
// instead of &PlainFormatter{} to any LoggerBuilder.AddHandler(...) call
// in main.go — nothing else changes.
