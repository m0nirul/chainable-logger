package middleware

import (
	"log"
	"os"
)

type FileLogger struct {
	file   *os.File
	logger *log.Logger
}

func NewFileLogger(filePath string) (*FileLogger, error) {
	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}
	return &FileLogger{
		file:   file,
		logger: log.New(file, "", log.LstdFlags),
	}, nil
}

func (f *FileLogger) Log(entry string) error {
	f.logger.Println(entry)
	return nil
}

func (f *FileLogger) Close() error {
	return f.file.Close()
}
