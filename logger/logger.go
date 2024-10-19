package logger

import "github.com/chainable-logger/logger/middleware"

// Logger represents the core logging structure
type Logger struct {
	middlewares []middleware.Middleware
}

// New creates a new Logger instance
func New() *Logger {
	return &Logger{
		middlewares: []middleware.Middleware{},
	}
}

// Use adds a middleware to the chain
func (l *Logger) Use(middleware middleware.Middleware) {
	l.middlewares = append(l.middlewares, middleware)
}

// Log processes the message through all chained middleware
func (l *Logger) Log(message string) {
	processedMessage := message
	for _, mw := range l.middlewares {
		processedMessage = mw.Process(processedMessage)
		if processedMessage == "" {
			break // Stop processing if middleware returns an empty string
		}
	}
	// Output the final processed message to the console or file
	if processedMessage != "" {
		l.output(processedMessage)
	}
}

// output handles the final logging output (placeholder implementation)
func (l *Logger) output(message string) {
	// Output logic would go here (e.g., printing to console or writing to a file)
	fmt.Println(message)
}