package main

import (
	"github.com/chainable-logger/logger"
	"github.com/chainable-logger/logger/middleware"
)

func main() {
	log := logger.NewLogger()

	// Add the new EnvFilterMiddleware to the chain
	log.Use(middleware.EnvFilterMiddleware)

	// Example log entries
	log.Info("Application started")
	log.Debug("Debugging application")
	log.Error("Application encountered an error")
}