// Package appender is the Strategy axis of "where the text goes" —
// console, file, and (someday) anything else, all behind one interface.
// Deliberately has no dependency on event, formatter, or level: an
// appender only ever sees an already-formatted line.
package appender

import (
	"fmt"
	"os"
	"sync"
)

/*
★ Strategy Pattern (destination) ────────────────────────────────────────
Where formatted output lands — stdout, a file, eventually a network
socket — is a second, independent axis of variation from Formatter.
Keeping it behind its own interface means a new destination never touches
Formatter or Handler code, and a handler can send JSON to a file and
plain text to the console through the identical chain shape.
──────────────────────────────────────────────────────────────────────────
*/
type Appender interface {
	Write(line string) error
}

// ConsoleAppender writes to stdout. Guarded by its own mutex so two
// goroutines logging at the same instant can't interleave mid-line.
type ConsoleAppender struct {
	mu sync.Mutex
}

func NewConsoleAppender() *ConsoleAppender {
	return &ConsoleAppender{}
}

func (c *ConsoleAppender) Write(line string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, err := fmt.Println(line)
	return err
}

// FileAppender writes one line per call to an open file. Same mutex
// discipline as ConsoleAppender — os.File.Write is not guaranteed atomic
// for concurrent unsynchronized callers, so without this lock two
// goroutines writing at once can produce one garbled, interleaved line.
// See handler_test.go for a test built specifically to catch that failure.
type FileAppender struct {
	mu   sync.Mutex
	file *os.File
}

func NewFileAppender(path string) (*FileAppender, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}
	return &FileAppender{file: f}, nil
}

func (f *FileAppender) Write(line string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, err := f.file.WriteString(line + "\n")
	return err
}

func (f *FileAppender) Close() error {
	return f.file.Close()
}
