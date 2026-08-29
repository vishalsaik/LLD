// Package handler implements the Chain of Responsibility: each LevelHandler
// owns one severity threshold plus one (formatter, appender) pair, and
// always forwards to the next handler regardless of its own outcome.
package handler

import (
	"fmt"
	"os"

	"lld/logger-system/appender"
	"lld/logger-system/event"
	"lld/logger-system/formatter"
	"lld/logger-system/level"
)

/*
★ Chain of Responsibility Pattern ────────────────────────────────────────
A single if/else on level works for one destination, but real logging
setups route different severities to different places at once — WARN and
above to the console, ERROR and above *also* to a file. Modeling each
severity tier as its own handler, each holding its own threshold plus one
Formatter/Appender pair and always forwarding to the next, means that
routing falls out of which handlers exist and how they're ordered, not
out of conditional logic anyone has to write by hand.

This chain deliberately never stops early — see DESIGN.md for why: every
handler whose threshold is met acts, not just the first one, because each
handler represents an independent destination rather than a mutually
exclusive path.
───────────────────────────────────────────────────────────────────────────
*/
type Handler interface {
	SetNext(next Handler)
	Handle(e event.LogEvent)
}

// LevelHandler owns one (level threshold, formatter, appender) triple. If
// the event meets its threshold it formats and writes; either way it
// passes the event on to whatever's next in the chain.
type LevelHandler struct {
	level     level.LogLevel
	formatter formatter.Formatter
	appender  appender.Appender
	next      Handler
}

func NewLevelHandler(l level.LogLevel, f formatter.Formatter, a appender.Appender) *LevelHandler {
	return &LevelHandler{level: l, formatter: f, appender: a}
}

func (h *LevelHandler) SetNext(next Handler) {
	h.next = next
}

func (h *LevelHandler) Handle(e event.LogEvent) {
	if e.Level >= h.level {
		if err := h.appender.Write(h.formatter.Format(e)); err != nil {
			fmt.Fprintf(os.Stderr, "logger: appender write failed: %v\n", err)
		}
	}
	if h.next != nil {
		h.next.Handle(e)
	}
}
