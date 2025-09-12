package main

import (
	"log"

	"jitoflow-backend/internal/app"
)

func main() {
	// Print version information
	app.PrintVersion()

	// Create and start the application
	application, err := app.New()
	if err != nil {
		log.Fatalf("Failed to create application: %v", err)
	}

	// Start the application
	if err := application.Start(); err != nil {
		log.Fatalf("Failed to start application: %v", err)
	}
}
