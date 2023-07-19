package logger

import (
	"fmt"
)

type Logger struct {
	middleware []func(string) string
}

func New() *Logger {
	return &Logger{
		middleware: []func(string) string{},
	}
}

func (l *Logger) Use(mw func(string) string) {
	l.middleware = append(l.middleware, mw)
}

func (l *Logger) log(level string, msg string) {
	processedMsg := msg
	for _, mw := range l.middleware {
		processedMsg = mw(processedMsg)
	}
	fmt.Printf("[%s] %s\n", level, processedMsg)
}

func (l *Logger) Info(msg string) {
	l.log("INFO", msg)
}