package app

import (
	"os"
	"testing"
)

func TestAppCreation(t *testing.T) {
	// Set up test environment variables
	setTestEnvVars()
	defer cleanupTestEnvVars()

	// Test app creation
	app, err := New()
	if err != nil {
		t.Fatalf("Failed to create app: %v", err)
	}

	if app == nil {
		t.Fatal("App should not be nil")
	}

	// Test that all components are initialized
	if app.config == nil {
		t.Error("Config should not be nil")
	}

	if app.server == nil {
		t.Error("Server should not be nil")
	}

	if app.jupiterRepo == nil {
		t.Error("Jupiter repository should not be nil")
	}

	if app.solanaRepo == nil {
		t.Error("Solana repository should not be nil")
	}

	if app.jupiterService == nil {
		t.Error("Jupiter service should not be nil")
	}

	if app.jitoService == nil {
		t.Error("Jito service should not be nil")
	}
}

func TestAppHealth(t *testing.T) {
	// Set up test environment variables
	setTestEnvVars()
	defer cleanupTestEnvVars()

	app, err := New()
	if err != nil {
		t.Fatalf("Failed to create app: %v", err)
	}

	// Test health check
	health := app.Health()
	if !health {
		t.Error("App should be healthy")
	}
}

func TestAppConfig(t *testing.T) {
	// Set up test environment variables
	setTestEnvVars()
	defer cleanupTestEnvVars()

	app, err := New()
	if err != nil {
		t.Fatalf("Failed to create app: %v", err)
	}

	config := app.Config()
	if config == nil {
		t.Error("Config should not be nil")
	}

	// Test config values
	if config.App.Environment != "test" {
		t.Errorf("Expected environment 'test', got '%s'", config.App.Environment)
	}
}

func TestAppAccessors(t *testing.T) {
	// Set up test environment variables
	setTestEnvVars()
	defer cleanupTestEnvVars()

	app, err := New()
	if err != nil {
		t.Fatalf("Failed to create app: %v", err)
	}

	// Test accessors
	if app.Server() == nil {
		t.Error("Server accessor should not return nil")
	}

	if app.JupiterService() == nil {
		t.Error("JupiterService accessor should not return nil")
	}

	if app.JitoService() == nil {
		t.Error("JitoService accessor should not return nil")
	}

	jupiterRepo, jitoRepo, solanaRepo := app.Repositories()
	if jupiterRepo == nil {
		t.Error("Jupiter repository should not be nil")
	}
	if jitoRepo == nil {
		t.Error("Jito repository should not be nil")
	}
	if solanaRepo == nil {
		t.Error("Solana repository should not be nil")
	}
}

func TestVersionInfo(t *testing.T) {
	version := GetVersion()
	if version == nil {
		t.Fatal("Version info should not be nil")
	}

	if version.Version == "" {
		t.Error("Version should not be empty")
	}

	if version.GoVersion == "" {
		t.Error("Go version should not be empty")
	}

	// Test version string
	versionString := GetVersionString()
	if versionString == "" {
		t.Error("Version string should not be empty")
	}
}

// Helper functions for testing

func setTestEnvVars() {
	os.Setenv("APP_ENV", "test")
	os.Setenv("SERVER_PORT", "8080")
	os.Setenv("SERVER_HOST", "localhost")
	os.Setenv("JUPITER_BASE_URL", "https://quote-api.jup.ag")
	os.Setenv("JUPITER_API_VERSION", "v6")
	os.Setenv("JITO_BLOCK_ENGINE_URL", "https://mainnet.block-engine.jito.wtf")
	os.Setenv("JITO_TIP_ACCOUNT_KEY", "dGVzdC1rZXktZm9yLXRlc3Rpbmc=") // base64 encoded test key
	os.Setenv("JITO_TIP_AMOUNT", "1000")
	os.Setenv("SOLANA_RPC_URL", "https://api.mainnet-beta.solana.com")
	os.Setenv("DEBUG", "false")
}

func cleanupTestEnvVars() {
	envVars := []string{
		"APP_ENV", "SERVER_PORT", "SERVER_HOST", "JUPITER_BASE_URL",
		"JUPITER_API_VERSION", "JITO_BLOCK_ENGINE_URL", "JITO_TIP_ACCOUNT_KEY",
		"JITO_TIP_AMOUNT", "SOLANA_RPC_URL", "DEBUG",
	}

	for _, env := range envVars {
		os.Unsetenv(env)
	}
}

// Benchmark tests
func BenchmarkAppCreation(b *testing.B) {
	setTestEnvVars()
	defer cleanupTestEnvVars()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		app, err := New()
		if err != nil {
			b.Fatalf("Failed to create app: %v", err)
		}
		_ = app
	}
}

func BenchmarkAppHealth(b *testing.B) {
	setTestEnvVars()
	defer cleanupTestEnvVars()

	app, err := New()
	if err != nil {
		b.Fatalf("Failed to create app: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = app.Health()
	}
}
