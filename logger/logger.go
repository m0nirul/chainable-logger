package logger

// LogEntry represents a log entry.
type LogEntry struct {
	Level   string
	Message string
}

// LogHandler defines the signature for a logging middleware function.
type LogHandler func(entry *LogEntry)

// Logger is the main logger that processes log entries through middleware.
type Logger struct {
	middleware LogHandler
}

// New creates a new logger instance.
func New(handler LogHandler) *Logger {
	return &Logger{
		middleware: handler,
	}
}

// Log processes a message and level through the middleware chain.
func (l *Logger) Log(level, message string) {
	entry := &LogEntry{
		Level:   level,
		Message: message,
	}
	if l.middleware != nil {
		l.middleware(entry)
	}
}