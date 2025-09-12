package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// LifecycleManager manages application lifecycle
type LifecycleManager struct {
	app *App
}

// NewLifecycleManager creates a new lifecycle manager
func NewLifecycleManager(app *App) *LifecycleManager {
	return &LifecycleManager{
		app: app,
	}
}

// Run runs the application with graceful shutdown
func (lm *LifecycleManager) Run() error {
	// Channel to receive OS signals
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Channel to receive startup errors
	startErr := make(chan error, 1)

	// Start the application in a goroutine
	go func() {
		if err := lm.app.Start(); err != nil {
			startErr <- err
		}
	}()

	// Wait for either startup error or shutdown signal
	select {
	case err := <-startErr:
		return fmt.Errorf("application startup failed: %w", err)
	case sig := <-quit:
		fmt.Printf("\nReceived signal: %v\n", sig)
		return lm.gracefulShutdown()
	}
}

// gracefulShutdown performs graceful shutdown
func (lm *LifecycleManager) gracefulShutdown() error {
	fmt.Println("Starting graceful shutdown...")

	// Create a context with timeout for shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Channel to track shutdown completion
	done := make(chan error, 1)

	go func() {
		done <- lm.app.Stop()
	}()

	// Wait for shutdown to complete or timeout
	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("shutdown failed: %w", err)
		}
		fmt.Println("✅ Graceful shutdown completed")
		return nil
	case <-ctx.Done():
		return fmt.Errorf("shutdown timeout exceeded")
	}
}

// RunWithLifecycle runs the application with lifecycle management
func RunWithLifecycle() error {
	// Create application
	application, err := New()
	if err != nil {
		return fmt.Errorf("failed to create application: %w", err)
	}

	// Create lifecycle manager
	lifecycle := NewLifecycleManager(application)

	// Run with lifecycle management
	return lifecycle.Run()
}

// Health check functionality
func (lm *LifecycleManager) HealthCheck() error {
	if !lm.app.Health() {
		return fmt.Errorf("application health check failed")
	}
	return nil
}

// Restart restarts the application
func (lm *LifecycleManager) Restart() error {
	fmt.Println("Restarting application...")

	// Stop the current application
	if err := lm.app.Stop(); err != nil {
		return fmt.Errorf("failed to stop application during restart: %w", err)
	}

	// Create a new application instance
	newApp, err := New()
	if err != nil {
		return fmt.Errorf("failed to create new application instance: %w", err)
	}

	// Update the reference
	lm.app = newApp

	// Start the new application
	return lm.app.Start()
}
