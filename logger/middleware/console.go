package middleware

import (
	"fmt"
	"github.com/yourusername/chainable-logger/logger"
)

// ConsoleMiddleware represents a simple middleware that outputs logs to the console
func ConsoleMiddleware(next logger.LogHandler) logger.LogHandler {
	return func(entry logger.LogEntry) {
		fmt.Printf("[%s] %s\n", entry.Level, entry.Message)
		if next != nil {
			next(entry)
		}
	}
}