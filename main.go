package main

import (
	"github.com/yourusername/chainable-logger/logger"
	"github.com/yourusername/chainable-logger/logger/middleware"
)

func main() {
	log := logger.NewLogger(
		middleware.ConsoleMiddleware,
	)

	log.Info("Application has started")
	log.Warn("This is a warning")
	log.Error("An error occurred")
}
