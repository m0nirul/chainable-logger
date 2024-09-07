package middleware

import (
	"fmt"
	"os"
	"time"

	"github.com/yourusername/chainable-logger/logger"
)

// ConsoleMiddleware outputs logs to the console
func ConsoleMiddleware(next logger.Handler) logger.Handler {
	return func(entry logger.Entry) {
		if entry.Timestamp.IsZero() {
			entry.Timestamp = time.Now()
		}

		// Fixed missing newline in console output
		output := fmt.Sprintf("[%s] [%s]: %s\n", entry.Timestamp.Format(time.RFC3339), entry.Level, entry.Message)
		_, _ = os.Stdout.WriteString(output)

		if next != nil {
			next(entry)
		}
	}
}
