// Package logger is the Singleton entry point: one process, one owner of
// the configured Handler chain (and, transitively, any open file handles
// behind it).
package logger

import (
	"sync"

	"lld/logger-system/event"
	"lld/logger-system/handler"
	"lld/logger-system/level"
)

/*
★ Singleton Pattern ──────────────────────────────────────────────────────
A FileAppender holds an open *os.File. Two independent Logger instances
configured to write the same path would each open their own file
descriptor — the per-appender mutex only protects one FileAppender's
writes against each other, not two separate FileAppenders pointed at the
same file. One process needs one owner of that file handle. Same
shared-mutable-resource argument as ParkingLot in parking-lot-system/,
applied here to file handles instead of parking spots.
───────────────────────────────────────────────────────────────────────────
*/
type Logger struct {
	chain handler.Handler
}

var (
	instance *Logger
	once     sync.Once
)

// InitLogger builds the Singleton from a configured chain. Only the
// first caller's chain takes effect — later calls return the
// already-built instance, same as any Singleton accessor.
func InitLogger(chain handler.Handler) *Logger {
	once.Do(func() {
		instance = &Logger{chain: chain}
	})
	return instance
}

// GetLogger returns the already-initialized Logger, or nil if InitLogger
// hasn't been called yet. Calling once.Do here too (even with a no-op) is
// load-bearing, not decorative: sync.Once only synchronizes calls that go
// through Do, so a bare "return instance" would race with InitLogger's
// write on any goroutine that didn't itself call InitLogger first — this
// makes every GetLogger call synchronize-after whichever goroutine's
// once.Do actually ran the initializer. See logger_test.go for the
// reproduction that caught this.
func GetLogger() *Logger {
	once.Do(func() {})
	return instance
}

func (l *Logger) log(lvl level.LogLevel, message string) {
	if l == nil || l.chain == nil {
		return
	}
	l.chain.Handle(event.NewLogEvent(lvl, message))
}

func (l *Logger) Debug(message string) { l.log(level.DEBUG, message) }
func (l *Logger) Info(message string)  { l.log(level.INFO, message) }
func (l *Logger) Warn(message string)  { l.log(level.WARN, message) }
func (l *Logger) Error(message string) { l.log(level.ERROR, message) }
func (l *Logger) Fatal(message string) { l.log(level.FATAL, message) }
