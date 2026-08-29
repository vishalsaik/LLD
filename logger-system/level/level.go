// Package level defines the ordered severity scale every other package in
// this system compares against. Has no dependency on anything else here.
package level

// LogLevel is an ordered severity. Backed by iota so handlers can ask
// "is this event severe enough for me?" with a plain integer comparison —
// the ordering is the entire reason it's an int and not a string.
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
	FATAL
)

func (l LogLevel) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	case FATAL:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}
