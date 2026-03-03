package vmnodeagent

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/tilaxi/vm-node-agent/handler"
	"github.com/tilaxi/vm-node-agent/internal/config"
	"github.com/tilaxi/vm-node-agent/usecase"
)

func RunAPI() error {
	envs, err := config.LoadEnvironments()
	if err != nil {
		return err
	}

	log.Printf("Starting vm-node-agent service on port %s", envs.AppPort)
	log.Printf("Graceful shutdown timeout: %v", envs.ShutdownTimeout)

	// Initialize use case
	useCase := usecase.NewUseCase()

	app := fiber.New(fiber.Config{
		DisableStartupMessage: false,
	})

	h := handler.NewHTTPHandler(useCase)
	h.Register(app)

	// Channel to listen for errors coming from the listener
	serverErrors := make(chan error, 1)

	// Start the server in a goroutine
	go func() {
		log.Printf("Server is listening on :%s", envs.AppPort)
		serverErrors <- app.Listen(":" + envs.AppPort)
	}()

	// Channel to listen for interrupt or terminate signals from OS
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)

	// Block until we receive an error or shutdown signal
	select {
	case err := <-serverErrors:
		return fmt.Errorf("server error: %w", err)

	case sig := <-shutdown:
		log.Printf("Received shutdown signal: %v. Starting graceful shutdown...", sig)

		// Create context with timeout for graceful shutdown
		ctx, cancel := context.WithTimeout(context.Background(), envs.ShutdownTimeout)
		defer cancel()

		// Attempt graceful shutdown of Fiber server
		log.Println("Shutting down HTTP server...")
		if err := app.ShutdownWithContext(ctx); err != nil {
			log.Printf("Error during HTTP server shutdown: %v", err)
			// Force shutdown
			if err := app.Shutdown(); err != nil {
				log.Printf("Error during forced HTTP server shutdown: %v", err)
			}
		} else {
			log.Println("HTTP server shutdown completed successfully")
		}

		log.Println("VM Node Agent service stopped successfully")
	}

	return nil
}
