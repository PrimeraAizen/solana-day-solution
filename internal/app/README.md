# Internal App Package

This package contains the core application structure and lifecycle management for the JitoFlow DEX Aggregator Backend.

## Structure

```
internal/app/
├── app.go           # Main application struct and initialization
├── app_test.go      # Application tests
├── lifecycle.go     # Application lifecycle management
├── version.go       # Version information and build metadata
└── README.md        # This file
```

## Components

### app.go
- **App struct**: Central application container that holds all dependencies
- **Dependency injection**: Initializes repositories, services, and HTTP server
- **Configuration management**: Loads and validates application configuration
- **Health checks**: Provides application health status

### lifecycle.go
- **LifecycleManager**: Manages application startup and shutdown
- **Graceful shutdown**: Handles OS signals for clean application termination
- **Restart functionality**: Supports application restart without downtime

### version.go
- **Version information**: Stores build-time metadata
- **Build metadata**: Git commit, build time, Go version
- **Version utilities**: Formatted version strings and info structs

## Usage

### Basic Usage

```go
package main

import (
    "log"
    "jitoflow-backend/internal/app"
)

func main() {
    // Create application
    application, err := app.New()
    if err != nil {
        log.Fatalf("Failed to create application: %v", err)
    }

    // Start application
    if err := application.Start(); err != nil {
        log.Fatalf("Failed to start application: %v", err)
    }
}
```

### With Lifecycle Management

```go
package main

import (
    "log"
    "jitoflow-backend/internal/app"
)

func main() {
    // Run with automatic lifecycle management
    if err := app.RunWithLifecycle(); err != nil {
        log.Fatalf("Application failed: %v", err)
    }
}
```

## Testing

The package includes comprehensive tests for:

- Application creation and initialization
- Dependency injection validation
- Health checks
- Configuration loading
- Version information
- Benchmarks for performance testing

Run tests:
```bash
go test ./internal/app -v
```

Run benchmarks:
```bash
go test ./internal/app -bench=.
```

## Configuration

The application automatically loads configuration from:
1. Environment variables
2. `.env` file (if present)
3. Default values

Required environment variables for production:
- `JITO_TIP_ACCOUNT_KEY`: Base64 encoded Solana private key for tips

## Health Checks

The application provides health check functionality:

```go
// Check if application is healthy
healthy := app.Health()

// Get detailed health status
config := app.Config()
server := app.Server()
```

## Graceful Shutdown

The lifecycle manager handles:
- SIGINT and SIGTERM signals
- Graceful HTTP server shutdown
- Resource cleanup
- Configurable shutdown timeout

## Dependency Access

Access to application components:

```go
// Get services
jupiterService := app.JupiterService()
jitoService := app.JitoService()

// Get repositories
jupiterRepo, jitoRepo, solanaRepo := app.Repositories()

// Get configuration
config := app.Config()

// Get HTTP server
server := app.Server()
```

## Error Handling

All initialization errors are wrapped with context:
- Configuration loading errors
- Repository initialization errors
- Service creation errors
- Server startup errors

## Production Considerations

1. **Resource Management**: All resources are properly cleaned up during shutdown
2. **Error Handling**: Comprehensive error handling with context
3. **Health Checks**: Built-in health check functionality
4. **Observability**: Structured logging and startup information
5. **Security**: Secure handling of sensitive configuration data

## Extension Points

The app structure is designed to be easily extended:

- Add new repositories in `initRepositories()`
- Add new services in `initServices()`
- Add health checks in `Health()`
- Add cleanup logic in `Stop()`
- Add startup logic in `Start()`
