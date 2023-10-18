// Existing content of logger.go

package logger

// LogEntry represents a single log entry.
type LogEntry struct {
	Level   LogLevel
	Message string
}

// LogLevel is the enumeration for log levels.
type LogLevel int

const (
	LevelInfo LogLevel = iota
	LevelWarn
	LevelError
)

// NextMiddlewareFunc defines the type for middleware chaining.
type NextMiddlewareFunc func(log LogEntry)
