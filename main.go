package main

import (
	"fmt"
	"logger"
)

func main() {
	log := logger.New()
	
	err := log.Log("info", "Test log without middleware")
	if err != nil {
		fmt.Println("Error:", err)
	}
}