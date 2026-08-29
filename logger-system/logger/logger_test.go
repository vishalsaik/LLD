package logger

import (
	"sync"
	"testing"

	"lld/logger-system/appender"
	"lld/logger-system/formatter"
	"lld/logger-system/handler"
	"lld/logger-system/level"
)

// TestGetLoggerSynchronizesWithInitLogger is a regression test for a real
// data race caught during code review: GetLogger() used to return the
// package-level `instance` directly, without going through once.Do, so it
// raced with InitLogger's write whenever a consumer called GetLogger from
// a different goroutine than the one that initialized the logger — exactly
// the documented usage pattern. Run with -race; a regression here means
// GetLogger has stopped synchronizing against once.Do again.
func TestGetLoggerSynchronizesWithInitLogger(t *testing.T) {
	chain := handler.NewLevelHandler(level.DEBUG, formatter.PlainFormatter{}, appender.NewConsoleAppender())

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		InitLogger(chain)
	}()
	go func() {
		defer wg.Done()
		_ = GetLogger()
	}()
	wg.Wait()
}
