package logger

type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
	FATAL
)

type LogEntry struct {
	Level   LogLevel
	Message string
}

type NextHandler func(entry *LogEntry)

// Logger struct and other related methods
// (omitted for brevity)
