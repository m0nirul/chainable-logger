package middleware

import (
	"github.com/example/chainable-logger/logger"
)

type LevelFilter struct {
	MinLevel int
}

func (l *LevelFilter) Process(entry logger.LogEntry, next logger.NextHandler) {
	if entry.Level >= l.MinLevel {
		next(entry)
	}
}

func NewLevelFilter(minLevel int) *LevelFilter {
	return &LevelFilter{MinLevel: minLevel}
}