package vmnodeagent

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tilaxi/vm-node-agent/handler"
	"github.com/tilaxi/vm-node-agent/internal/config"
	"github.com/tilaxi/vm-node-agent/internal/log"
)

// RunAPI initializes and starts the VM Node Agent service
func RunAPI() error {
	log.Info.Println("VM Node Agent service starting...")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Error.Printf("Failed to load configuration: %v", err)
		return err
	}

	// Initialize HTTP server
	server := handler.NewServer(cfg.Address())

	// Channel to listen for errors from the server
	serverErrors := make(chan error, 1)

	// Start HTTP server in a goroutine
	go func() {
		log.Info.Printf("HTTP server listening on %s", cfg.Address())
		serverErrors <- server.Start()
	}()

	// Channel to listen for interrupt signals for graceful shutdown
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)

	// Block until we receive a signal or an error
	select {
	case err := <-serverErrors:
		return err

	case sig := <-shutdown:
		log.Info.Printf("Received signal %v, initiating graceful shutdown...", sig)

		// Create context with 30 second timeout for shutdown
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		// Attempt graceful shutdown
		if err := server.Shutdown(ctx); err != nil {
			log.Error.Printf("Error during graceful shutdown: %v", err)
			// Force shutdown if graceful shutdown fails
			return err
		}

		// Check if shutdown completed within timeout
		if ctx.Err() == context.DeadlineExceeded {
			log.Error.Println("Graceful shutdown timed out")
			return errors.New("shutdown timeout exceeded")
		}

		log.Info.Println("VM Node Agent service stopped gracefully")
	}

	return nil
}
