package http

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"

	"jitoflow-backend/internal/config"
	"jitoflow-backend/internal/service"
)

// Server represents the HTTP server
type Server struct {
	httpServer *http.Server
	handler    *Handler
	config     *config.Config
}

// NewServer creates a new HTTP server
func NewServer(cfg *config.Config, jupiterService service.JupiterService, jitoService service.JitoService) *Server {
	// Set Gin mode based on environment
	if cfg.App.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else if cfg.App.Environment == "test" {
		gin.SetMode(gin.TestMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	// Create Gin router
	router := gin.New()

	// Setup middleware
	SetupMiddleware(router, cfg)

	// Create handler
	handler := NewHandler(jupiterService, jitoService)

	// Setup routes
	handler.SetupRoutes(router)

	// Create HTTP server
	httpServer := &http.Server{
		Addr:         fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	return &Server{
		httpServer: httpServer,
		handler:    handler,
		config:     cfg,
	}
}

// Start starts the HTTP server
func (s *Server) Start() error {
	fmt.Printf("Starting server on %s\n", s.httpServer.Addr)
	
	// Start server in a goroutine
	go func() {
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("Failed to start server: %v\n", err)
			os.Exit(1)
		}
	}()

	fmt.Printf("Server started successfully on %s\n", s.httpServer.Addr)
	
	// Wait for interrupt signal to gracefully shutdown the server
	s.waitForShutdown()
	
	return nil
}

// Stop stops the HTTP server gracefully
func (s *Server) Stop() error {
	fmt.Println("Shutting down server...")

	// Create a context with timeout for shutdown
	ctx, cancel := context.WithTimeout(context.Background(), s.config.Server.ShutdownTimeout)
	defer cancel()

	// Shutdown the server
	if err := s.httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("failed to shutdown server: %w", err)
	}

	fmt.Println("Server shutdown completed")
	return nil
}

// waitForShutdown waits for interrupt signals and handles graceful shutdown
func (s *Server) waitForShutdown() {
	// Create channel to receive OS signals
	quit := make(chan os.Signal, 1)
	
	// Register the channel to receive specific signals
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	
	// Block until a signal is received
	sig := <-quit
	fmt.Printf("Received signal: %v\n", sig)
	
	// Perform graceful shutdown
	if err := s.Stop(); err != nil {
		fmt.Printf("Error during shutdown: %v\n", err)
		os.Exit(1)
	}
}

// Health returns the health status of the server
func (s *Server) Health() bool {
	// In production, you might want to check:
	// - Database connectivity
	// - External service availability
	// - Resource usage
	// etc.
	return true
}

// GetRouter returns the Gin router (useful for testing)
func (s *Server) GetRouter() *gin.Engine {
	return s.httpServer.Handler.(*gin.Engine)
}

// GetHandler returns the HTTP handler
func (s *Server) GetHandler() *Handler {
	return s.handler
}
