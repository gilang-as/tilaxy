package handler

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/tilaxi/vm-node-agent/internal/log"
)

// Server wraps the HTTP server
type Server struct {
	router *chi.Mux
	srv    *http.Server
}

// NewServer creates a new HTTP server instance
func NewServer(addr string) *Server {
	s := &Server{
		router: chi.NewRouter(),
	}

	// Setup middleware chain
	s.setupMiddleware()

	// Setup routes
	s.setupRoutes()

	// Create HTTP server
	s.srv = &http.Server{
		Addr:         addr,
		Handler:      s.router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return s
}

// setupMiddleware configures the middleware chain
func (s *Server) setupMiddleware() {
	// Request ID middleware (must be first)
	s.router.Use(middleware.RequestID)

	// Logger middleware
	s.router.Use(middleware.Logger)

	// Recovery middleware (catches panics)
	s.router.Use(middleware.Recoverer)

	// CORS middleware (internal only - adjust as needed)
	s.router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"}, // TODO: Configure for internal only
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-ID"},
		ExposedHeaders:   []string{"X-Request-ID"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	// Timeout middleware
	s.router.Use(middleware.Timeout(30 * time.Second))
}

// setupRoutes configures all API routes
func (s *Server) setupRoutes() {
	// API v1 routes
	s.router.Route("/api/v1", func(r chi.Router) {
		// Health endpoint placeholder
		r.Get("/health", s.handleHealth)

		// VM management endpoints (placeholders)
		// These will be implemented in subsequent tickets
		r.Route("/vms", func(r chi.Router) {
			r.Get("/", s.handlePlaceholder)       // List VMs
			r.Post("/", s.handlePlaceholder)      // Create VM
			r.Get("/{id}", s.handlePlaceholder)   // Get VM
			r.Put("/{id}", s.handlePlaceholder)   // Update VM
			r.Delete("/{id}", s.handlePlaceholder) // Delete VM
			
			// VM operations
			r.Post("/{id}/start", s.handlePlaceholder) // Start VM
			r.Post("/{id}/stop", s.handlePlaceholder)  // Stop VM
		})
	})
}

// handleHealth is a placeholder health check handler
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}

// handlePlaceholder is a temporary handler for unimplemented endpoints
func (s *Server) handlePlaceholder(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
	w.Write([]byte(`{"error":"endpoint not yet implemented"}`))
}

// Start starts the HTTP server
func (s *Server) Start() error {
	log.Info.Printf("Starting HTTP server on %s", s.srv.Addr)
	
	if err := s.srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("server error: %w", err)
	}
	
	return nil
}

// Shutdown gracefully shuts down the HTTP server
func (s *Server) Shutdown(ctx context.Context) error {
	log.Info.Println("Shutting down HTTP server...")
	
	if err := s.srv.Shutdown(ctx); err != nil {
		return fmt.Errorf("server shutdown error: %w", err)
	}
	
	log.Info.Println("HTTP server stopped")
	return nil
}
