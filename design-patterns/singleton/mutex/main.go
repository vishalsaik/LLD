package main

import (
	"fmt"
	"sync"
)

// Logger — singleton using explicit Mutex (double-checked locking).
// More verbose than sync.Once but shows the locking mechanics explicitly.
type Logger struct {
	Level  string
	Prefix string
}

var (
	loggerInstance *Logger
	mu             sync.Mutex
)

// GetLogger returns the Logger singleton.
// TODO: implement double-checked locking (8-10 lines).
//
//	Step 1 — fast path:  if loggerInstance != nil { return loggerInstance }
//	Step 2 — slow path:  mu.Lock() / defer mu.Unlock()
//	Step 3 — re-check:   if loggerInstance == nil { create it }
//	Step 4 — return loggerInstance
//
// Why check twice? Two goroutines can both pass step 1 simultaneously.
// The second check (inside the lock) ensures only one creates the instance.
func GetLogger() *Logger {
	if loggerInstance != nil {
		return loggerInstance
	}
	mu.Lock()
	if loggerInstance == nil {
		loggerInstance = &Logger{
			Level:  "INFO",
			Prefix: "Logging",
		}
	}
	defer mu.Unlock()
	return loggerInstance
}

func main() {
	l1 := GetLogger()
	l2 := GetLogger()

	fmt.Println("Same pointer?", l1 == l2)

	l1.Level = "INFO"
	fmt.Println("Level via l2:", l2.Level) // must be "INFO"
}
