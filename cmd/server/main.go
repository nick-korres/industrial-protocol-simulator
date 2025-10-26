package main

import (
	"log"

	"github.com/nick-korres/industrial-protocol-simulator/internal/api"
)

func main() {
	log.Println("Industrial Protocol Simulator starting...")

	// Setup API router
	router := api.SetupRouter()

	// Start server
	log.Println("Starting API server on :8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}