package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/nick-korres/industrial-protocol-simulator/internal/api"
)

func main() {
	log.Println("Industrial Protocol Simulator starting...")
	const dataDir = "./data"

	// Create data directory if it doesn't exist
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		log.Fatalf("Failed to create data directory: %v", err)
	}

	dbFile := filepath.Join(dataDir, "simulator.db")

	// Initialize API dependencies (storage, server managers)
	if err := api.Initialize(dbFile); err != nil {
		log.Fatalf("Failed to initialize: %v", err)
	}

	// Setup API router
	router := api.SetupRouter()

	// Create HTTP server
	srv := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	// Start server in goroutine
	go func() {
		log.Println("Starting API server on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal (Ctrl+C)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down gracefully...")

	// Shutdown API (stop protocol servers, close database)
	if err := api.Shutdown(); err != nil {
		log.Printf("Error during shutdown: %v", err)
	}

	// Shutdown HTTP server with 5 second timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped")
}
