package app

import (
	"fmt"

	"jitoflow-backend/internal/config"
	httpDelivery "jitoflow-backend/internal/delivery/http"
	"jitoflow-backend/internal/repository"
	"jitoflow-backend/internal/service"
)

// App represents the application
type App struct {
	config     *config.Config
	server     *httpDelivery.Server
	
	// Repositories
	jupiterRepo repository.JupiterRepository
	jitoRepo    repository.JitoRepository
	solanaRepo  repository.SolanaRepository
	
	// Services
	jupiterService service.JupiterService
	jitoService    service.JitoService
}

// New creates a new application instance
func New() (*App, error) {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load configuration: %w", err)
	}

	// Initialize application
	app, err := initializeApp(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize application: %w", err)
	}

	return app, nil
}

// initializeApp initializes the application with all dependencies
func initializeApp(cfg *config.Config) (*App, error) {
	app := &App{
		config: cfg,
	}

	// Initialize repositories
	if err := app.initRepositories(); err != nil {
		return nil, fmt.Errorf("failed to initialize repositories: %w", err)
	}

	// Initialize services
	if err := app.initServices(); err != nil {
		return nil, fmt.Errorf("failed to initialize services: %w", err)
	}

	// Initialize server
	if err := app.initServer(); err != nil {
		return nil, fmt.Errorf("failed to initialize server: %w", err)
	}

	return app, nil
}

// initRepositories initializes all repositories
func (a *App) initRepositories() error {
	// Initialize Jupiter repository
	a.jupiterRepo = repository.NewJupiterRepository(&a.config.Jupiter)

	// Initialize Solana repository
	a.solanaRepo = repository.NewSolanaRepository(&a.config.Solana)

	// Initialize Jito repository
	jitoRepo, err := repository.NewJitoRepository(&a.config.Jito)
	if err != nil {
		return fmt.Errorf("failed to create Jito repository: %w", err)
	}
	a.jitoRepo = jitoRepo

	return nil
}

// initServices initializes all services
func (a *App) initServices() error {
	// Initialize Jupiter service
	a.jupiterService = service.NewJupiterService(a.jupiterRepo)

	// Initialize Jito service
	a.jitoService = service.NewJitoService(a.jitoRepo, a.solanaRepo)

	return nil
}

// initServer initializes the HTTP server
func (a *App) initServer() error {
	// Create HTTP server
	a.server = httpDelivery.NewServer(a.config, a.jupiterService, a.jitoService)

	return nil
}

// Start starts the application
func (a *App) Start() error {
	// Print startup information
	a.printStartupInfo()

	// Start the HTTP server
	return a.server.Start()
}

// Stop stops the application gracefully
func (a *App) Stop() error {
	fmt.Println("Stopping application...")

	// Stop the HTTP server
	if err := a.server.Stop(); err != nil {
		return fmt.Errorf("failed to stop server: %w", err)
	}

	// Additional cleanup can be added here
	// For example: closing database connections, stopping background workers, etc.

	fmt.Println("Application stopped successfully")
	return nil
}

// printStartupInfo prints application startup information
func (a *App) printStartupInfo() {
	fmt.Println("==========================================")
	fmt.Println("🚀 JitoFlow DEX Aggregator Backend")
	fmt.Println("==========================================")
	fmt.Printf("Environment: %s\n", a.config.App.Environment)
	fmt.Printf("Debug Mode: %t\n", a.config.App.Debug)
	fmt.Printf("Log Level: %s\n", a.config.App.LogLevel)
	fmt.Printf("Server: %s:%s\n", a.config.Server.Host, a.config.Server.Port)
	fmt.Printf("Jupiter API: %s\n", a.config.Jupiter.BaseURL)
	fmt.Printf("Jito Block Engine: %s\n", a.config.Jito.BlockEngineURL)
	fmt.Printf("Solana RPC: %s\n", a.config.Solana.RPCURL)
	fmt.Println("==========================================")
}

// Health returns the health status of the application
func (a *App) Health() bool {
	// Check server health
	if !a.server.Health() {
		return false
	}

	// Additional health checks can be added here
	// For example: database connectivity, external service availability, etc.

	return true
}

// Config returns the application configuration
func (a *App) Config() *config.Config {
	return a.config
}

// Server returns the HTTP server instance
func (a *App) Server() *httpDelivery.Server {
	return a.server
}

// JupiterService returns the Jupiter service
func (a *App) JupiterService() service.JupiterService {
	return a.jupiterService
}

// JitoService returns the Jito service
func (a *App) JitoService() service.JitoService {
	return a.jitoService
}

// Repositories returns all repositories
func (a *App) Repositories() (repository.JupiterRepository, repository.JitoRepository, repository.SolanaRepository) {
	return a.jupiterRepo, a.jitoRepo, a.solanaRepo
}
