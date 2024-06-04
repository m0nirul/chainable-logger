package main

import (
	"log"
	"logger/middleware"
)

func main() {
	fileLogger, err := middleware.NewFileLogger("app.log")
	if err != nil {
		log.Fatalf("Failed to initialize file logger: %v", err)
	}
	defer fileLogger.Close()

	// Example logging
	fileLogger.Log("Starting the application...")
	fileLogger.Log("Application running...")
}