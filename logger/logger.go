package logger

import (
	"fmt"
	"os"
)

// Logger represents the main logging instance
// Responsible for managing middleware and output

type Logger struct {
	middlewares []Middleware
	outputs     []Output
}

// Middleware defines an interface for chainable log modifications
// Each middleware processes and optionally transforms log entries

type Middleware interface {
	Process(entry LogEntry) LogEntry
}

// Output defines an interface for log output destinations
// Each output is responsible for handling finalized log entries

type Output interface {
	Write(entry LogEntry) error
}

// LogEntry represents a single log entry
// Includes relevant metadata such as level, message, and timestamp

type LogEntry struct {
	Level     string
	Message   string
	Timestamp string
}

// New creates a new Logger instance
func New() *Logger {
	return &Logger{
		middlewares: []Middleware{},
		outputs:     []Output{},
	}
}

// AddMiddleware appends a middleware to the Logger
func (l *Logger) AddMiddleware(m Middleware) {
	l.middlewares = append(l.middlewares, m)
}

// AddOutput appends an output to the Logger
func (l *Logger) AddOutput(o Output) {
	l.outputs = append(l.outputs, o)
}

// Log processes and outputs log entries
func (l *Logger) Log(level, message string) {
	entry := LogEntry{
		Level:     level,
		Message:   message,
		Timestamp: fmt.Sprintf("%v", os.Time{}), // TODO: Replace with real timestamp
	}

	// Apply middleware processing
	for _, middleware := range l.middlewares {
		entry = middleware.Process(entry)
	}

	// Dispatch to outputs
	for _, output := range l.outputs {
		_ = output.Write(entry)
	}
}

// Example middleware and output implementations omitted.