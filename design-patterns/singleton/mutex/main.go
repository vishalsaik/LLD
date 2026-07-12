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

// GetLogger returns the Logger singleton using double-checked locking.
// Why check twice? Two goroutines can both pass the first check simultaneously.
// The second check (inside the lock) ensures only one creates the instance.
func GetLogger() *Logger {
	if loggerInstance != nil {
		return loggerInstance
	}
	mu.Lock()
	defer mu.Unlock()
	if loggerInstance == nil {
		loggerInstance = &Logger{
			Level:  "INFO",
			Prefix: "Logging",
		}
	}
	return loggerInstance
}

func main() {
	l1 := GetLogger()
	l2 := GetLogger()

	fmt.Println("Same pointer?", l1 == l2)

	l1.Level = "INFO"
	fmt.Println("Level via l2:", l2.Level) // must be "INFO"
}
