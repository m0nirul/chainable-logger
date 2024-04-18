package logger

import (
	"errors"
)

type Logger struct {
	middlewares []Middleware
}

type Middleware func(next LogFunc) LogFunc
type LogFunc func(level string, message string) error

func New() *Logger {
	return &Logger{
		middlewares: []Middleware{},
	}
}

func (l *Logger) Use(middleware Middleware) {
	l.middlewares = append(l.middlewares, middleware)
}

func (l *Logger) Log(level string, message string) error {
	if len(l.middlewares) == 0 {
		return errors.New("no middleware defined in the chain") // Safeguard against empty middleware chains
	}

	// Build middleware chain
	final := func(level string, message string) error {
		// Default behavior if no final handler exists
		return nil
	}

	for i := len(l.middlewares) - 1; i >= 0; i-- {
		final = l.middlewares[i](final)
	}

	return final(level, message)
}