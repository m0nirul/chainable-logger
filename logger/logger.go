package logger

import (
	"sync"
)

type Logger struct {
	middlewares []Middleware
	lock        sync.Mutex
}

type Middleware func(string) string

func NewLogger() *Logger {
	return &Logger{
		middlewares: []Middleware{},
	}
}

func (l *Logger) AddMiddleware(m Middleware) {
	l.lock.Lock()
	defer l.lock.Unlock()
	l.middlewares = append(l.middlewares, m)
}

func (l *Logger) Log(message string) {
	l.lock.Lock()
	defer l.lock.Unlock()

	if l.middlewares == nil {
		l.middlewares = []Middleware{} // Fix: Initialize middleware chain if nil
	}

	processedMessage := message
	for _, m := range l.middlewares {
		processedMessage = m(processedMessage)
	}

	// Output the final processed message
	output(processedMessage)
}

func output(message string) {
	// Implementation for outputting log messages
	println(message)
}