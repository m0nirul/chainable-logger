package logger

type LogEntry struct {
	Level   string
	Message string
}

type LogHandler func(entry LogEntry)

type Logger struct {
	handler LogHandler
}

func NewLogger(handler LogHandler) *Logger {
	return &Logger{
		handler: handler,
	}
}

func (l *Logger) Log(level string, message string) {
	l.handler(LogEntry{
		Level:   level,
		Message: message,
	})
}