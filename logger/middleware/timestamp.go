package middleware

import (
	"time"

	"github.com/chainable-logger/logger"
)

type TimestampMiddleware struct {
	Format string
}

func NewTimestampMiddleware(format string) *TimestampMiddleware {
	return &TimestampMiddleware{
		Format: format,
	}
}

func (t *TimestampMiddleware) Process(entry *logger.LogEntry) {
	if t.Format == "" {
		t.Format = time.RFC3339
	}

	entry.Timestamp = time.Now().Format(t.Format)
}
