package logger

import (
	"log"
)

type Middleware func(next Handler) Handler
type Handler func(LogEntry)

type LogEntry struct {
	Message string
	Level   string
	Time    string // Expecting ISO-8601 format
}

// Refactored function to optimize middleware chain execution
func NewLogger(middlewares ...Middleware) Handler {
	finalHandler := func(entry LogEntry) {
		log.Printf("[%s] %s", entry.Level, entry.Message)
	}

	// Wrapping middleware optimally
	for i := len(middlewares) - 1; i >= 0; i-- {
		next := finalHandler
		finalHandler = middlewares[i](next)
	}

	return finalHandler
}

func DefaultLogEntry(message string, level string) LogEntry {
	return LogEntry{
		Message: message,
		Level:   level,
		Time:    "2023-10-05T12:00:00Z", // Example static timestamp
	}
}