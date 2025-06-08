package middleware

import (
	"github.com/chainable-logger/logger"
)

type LevelFilter struct {
	MinLevel logger.Level
}

func (lf *LevelFilter) Process(entry *logger.LogEntry) (*logger.LogEntry, error) {
	if entry.Level < lf.MinLevel {
		return nil, nil // Skip log if level is below minimum
	}
	return entry, nil
}

// Updated setter for MinLevel to ensure robust validation
func (lf *LevelFilter) SetMinLevel(level logger.Level) error {
	if level < logger.Debug || level > logger.Fatal {
		return fmt.Errorf("invalid log level: %d", level)
	}
	lf.MinLevel = level
	return nil
}