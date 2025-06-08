package main

import (
	"github.com/chainable-logger/logger"
	"github.com/chainable-logger/logger/middleware"
)

func main() {
	log := logger.New()

	levelFilter := &middleware.LevelFilter{}
	if err := levelFilter.SetMinLevel(logger.Info); err != nil {
		panic("Failed to set minimum log level: " + err.Error())
	}

	log.Use(levelFilter)
	log.Info("This is an info message.")
	log.Debug("This debug message will not appear.")
}