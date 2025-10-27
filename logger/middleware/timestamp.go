package middleware

import (
	"time"
	"logger" // Updated import to reflect the main logger package
)

// Middleware to add current timestamp to LogEntry
func TimestampMiddleware(next logger.Handler) logger.Handler {
	return func(entry logger.LogEntry) {
		entry.Time = time.Now().UTC().Format(time.RFC3339)
		next(entry)
	}
}