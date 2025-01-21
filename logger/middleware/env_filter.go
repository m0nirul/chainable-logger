package middleware

import (
	"os"

	"github.com/chainable-logger/logger"
)

// EnvFilterMiddleware filters out logs based on the environment set in ENV_LEVEL.
func EnvFilterMiddleware(next logger.Handler) logger.Handler {
	return func(entry logger.Entry) {
		envLevel := os.Getenv("LOG_ENV_LEVEL")
		if envLevel == "" || matchesLevel(envLevel, entry.Level) {
			next(entry)
		}
	}
}

func matchesLevel(envLevel, logLevel string) bool {
	// Example: Log only levels equal or higher to the desired env level
	levelPriority := map[string]int{
		"DEBUG": 1,
		"INFO": 2,
		"WARN": 3,
		"ERROR": 4,
		"FATAL": 5,
	}

	return levelPriority[logLevel] >= levelPriority[envLevel]
}