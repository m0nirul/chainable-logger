package middleware

import (
	"github.com/yourusername/chainable-logger/logger"
)

// ErrorFilterMiddleware filters out non-error log entries.
func ErrorFilterMiddleware(log logger.LogEntry, next logger.NextMiddlewareFunc) {
	if log.Level == logger.LevelError {
		next(log)
	}
}