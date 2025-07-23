package logger

type LogLevel int

const (
	DebugLevel LogLevel = iota
	InfoLevel
	WarnLevel
	ErrorLevel
	FatalLevel
)

type LogEntry struct {
	Level   LogLevel
	Message string
	Fields  map[string]interface{}
}

type MiddlewareFunc func(entry *LogEntry) error
