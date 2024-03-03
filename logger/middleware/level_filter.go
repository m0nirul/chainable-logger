package middleware

import (
	"github.com/your_org/chainable-logger/logger"
)

type LevelFilterMiddleware struct {
	MinLevel logger.LogLevel
}

func NewLevelFilter(minLevel logger.LogLevel) *LevelFilterMiddleware {
	return &LevelFilterMiddleware{MinLevel: minLevel}
}

func (m *LevelFilterMiddleware) Handle(entry *logger.LogEntry, next logger.NextHandler) {
	if entry.Level >= m.MinLevel {
		next(entry)
	}
}
