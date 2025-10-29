package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/tionis/gyroskop/internal/bot"
	"github.com/tionis/gyroskop/internal/database"
	"github.com/tionis/gyroskop/internal/metrics"
)

func main() {
	// Read bot token from environment variable
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN environment variable is required")
	}

	// Initialize database
	db, err := database.Init()
	if err != nil {
		log.Fatalf("Error initializing database: %v", err)
	}
	defer db.Close()

	// Start bot
	bot, err := bot.New(token, db)
	if err != nil {
		log.Fatalf("Error creating bot: %v", err)
	}

	// Set up signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start Prometheus metrics HTTP server
	metricsPort := os.Getenv("METRICS_PORT")
	if metricsPort == "" {
		metricsPort = "9090"
	}

	metricsServer := &http.Server{
		Addr: ":" + metricsPort,
	}
	http.Handle("/metrics", metrics.Handler())

	go func() {
		log.Printf("Starting metrics server on port %s", metricsPort)
		if err := metricsServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Metrics server error: %v", err)
		}
	}()

	// Start bot in a goroutine
	go bot.Run()

	// Wait for shutdown signal
	<-sigChan
	log.Println("Shutdown signal received, stopping bot...")
	bot.Stop()
	
	// Shutdown metrics server
	if err := metricsServer.Close(); err != nil {
		log.Printf("Error closing metrics server: %v", err)
	}
}
