package middleware

import (
	"fmt"
	"time"

	"github.com/yourusername/chainable-logger/logger"
)

// Console is a middleware for logging messages to the console
func Console(next logger.Handler) logger.Handler {
	return func(entry logger.Entry) {
		formattedTime := time.Now().Format("2006-01-02 15:04:05")
		formattedEntry := fmt.Sprintf("[%s] [%s]: %s", formattedTime, entry.Level, entry.Message)
		fmt.Println(formattedEntry)
		if next != nil {
			next(entry)
		}
	}
}
