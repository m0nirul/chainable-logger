package main

import (
	"github.com/chainable-logger/logger"
	"github.com/chainable-logger/logger/middleware"
)

func main() {
	log := logger.NewLogger()
	log.Use(middleware.NewTimestampMiddleware("").Process)
	log.Info("Application has started")
}
