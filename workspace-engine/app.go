package workspaceengine

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/jmoiron/sqlx"
	"github.com/tilaxi/workspace-engine/handler"
	"github.com/tilaxi/workspace-engine/internal/config"
	"github.com/tilaxi/workspace-engine/repository"
	"github.com/tilaxi/workspace-engine/usecase"

	_ "github.com/lib/pq"
)

func RunAPI() error {
	envs, err := config.LoadEnvironments()
	if err != nil {
		return err
	}

	log.Printf("Starting workspace-engine service on port %s", envs.AppPort)
	log.Printf("Graceful shutdown timeout: %v", envs.ShutdownTimeout)

	postgresReadConn, err := sqlx.Connect("postgres", envs.ReadPostgresDSN)
	if err != nil {
		return err
	}

	postgresWriteConn, err := sqlx.Connect("postgres", envs.WritePostgresDSN)
	if err != nil {
		return err
	}

	// Initialize repository and use case here
	pgRepository := repository.NewPostgres(postgresReadConn, postgresWriteConn)
	useCase := usecase.NewUseCase(pgRepository)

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

		// Close database connections
		log.Println("Closing database connections...")
		if err := postgresReadConn.Close(); err != nil {
			log.Printf("Error closing read database connection: %v", err)
		} else {
			log.Println("Read database connection closed successfully")
		}

		if err := postgresWriteConn.Close(); err != nil {
			log.Printf("Error closing write database connection: %v", err)
		} else {
			log.Println("Write database connection closed successfully")
		}

		log.Println("Graceful shutdown completed")
		return nil
	}
}
