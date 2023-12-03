package middleware

import (
	"fmt"
	"time"

	"github.com/yourusername/chainable-logger/logger"
)

// TimestampMiddleware adds a timestamp to the log entry.
func TimestampMiddleware(next logger.LogHandler) logger.LogHandler {
	return func(entry *logger.LogEntry) {
		entry.Message = fmt.Sprintf("[%s] %s", time.Now().Format(time.RFC3339), entry.Message)
		if next != nil {
			next(entry)
		}
	}
}