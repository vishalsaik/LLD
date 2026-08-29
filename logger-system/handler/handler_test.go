package handler

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"sync"
	"testing"

	"lld/logger-system/appender"
	"lld/logger-system/event"
	"lld/logger-system/formatter"
	"lld/logger-system/level"
)

// TestConcurrentLoggingNoGarbledLines fires many goroutines logging
// through the same FileAppender at once and checks the file afterward:
// every line must be complete and match the expected format, and the
// total line count must equal exactly what was written. Without the
// mutex in FileAppender.Write, concurrent unsynchronized writes can
// interleave mid-line and produce a line that matches neither goroutine's
// output — that's the failure mode this test exists to catch.
func TestConcurrentLoggingNoGarbledLines(t *testing.T) {
	path := "concurrent_test.log"
	defer os.Remove(path)

	a, err := appender.NewFileAppender(path)
	if err != nil {
		t.Fatalf("failed to open log file: %v", err)
	}
	h := NewLevelHandler(level.DEBUG, formatter.PlainFormatter{}, a)

	const goroutines = 20
	const perGoroutine = 50
	var wg sync.WaitGroup

	for g := range goroutines {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := range perGoroutine {
				h.Handle(event.NewLogEvent(level.INFO, fmt.Sprintf("worker-%d message-%d", g, i)))
			}
		}(g)
	}
	wg.Wait()
	a.Close()

	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("failed to reopen log file: %v", err)
	}
	defer f.Close()

	lineRe := regexp.MustCompile(`^\S+ \[INFO\] worker-\d+ message-\d+$`)
	scanner := bufio.NewScanner(f)
	lines := 0
	for scanner.Scan() {
		line := scanner.Text()
		if !lineRe.MatchString(line) {
			t.Fatalf("garbled or malformed line: %q", line)
		}
		lines++
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("scan error: %v", err)
	}

	want := goroutines * perGoroutine
	if lines != want {
		t.Fatalf("expected %d lines, got %d", want, lines)
	}
}
