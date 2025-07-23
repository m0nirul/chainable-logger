package middleware

import (
	"chainable-logger/logger"
)

type LevelFilter struct {
	MinLevel logger.LogLevel
}

func (lf *LevelFilter) Process(entry *logger.LogEntry, next logger.MiddlewareFunc) error {
	if entry.Level < lf.MinLevel {
		// Skip processing the entry if it doesn't meet the log level threshold
		return nil
	}
	return next(entry)
}

// Correctly handle invalid levels, setting a default minimum level if none is set
func NewLevelFilter(minLevel logger.LogLevel) *LevelFilter {
	if minLevel < logger.DebugLevel || minLevel > logger.FatalLevel {
		minLevel = logger.InfoLevel // default to InfoLevel if invalid
	}
	return &LevelFilter{MinLevel: minLevel}
}