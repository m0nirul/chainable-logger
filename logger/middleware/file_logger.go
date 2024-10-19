package middleware

import (
	"os"
)

// FileLogger middleware writes logs to a specific file
type FileLogger struct {
	FilePath string
}

// NewFileLogger creates a new instance of FileLogger
func NewFileLogger(filePath string) *FileLogger {
	return &FileLogger{FilePath: filePath}
}

// Process writes the log message to the specified file
func (f *FileLogger) Process(message string) string {
	file, err := os.OpenFile(f.FilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return message // Log to console if file writing fails
	}
	defer file.Close()

	file.WriteString(message + "\n") // Append the message to the log file
	return message
}