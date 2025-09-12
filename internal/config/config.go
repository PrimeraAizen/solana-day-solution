package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config represents the application configuration
type Config struct {
	Server   ServerConfig   `json:"server"`
	Jupiter  JupiterConfig  `json:"jupiter"`
	Jito     JitoConfig     `json:"jito"`
	Solana   SolanaConfig   `json:"solana"`
	App      AppConfig      `json:"app"`
}

// ServerConfig represents server configuration
type ServerConfig struct {
	Port            string        `json:"port"`
	Host            string        `json:"host"`
	ReadTimeout     time.Duration `json:"readTimeout"`
	WriteTimeout    time.Duration `json:"writeTimeout"`
	ShutdownTimeout time.Duration `json:"shutdownTimeout"`
	CORS            CORSConfig    `json:"cors"`
}

// CORSConfig represents CORS configuration
type CORSConfig struct {
	AllowOrigins     []string `json:"allowOrigins"`
	AllowMethods     []string `json:"allowMethods"`
	AllowHeaders     []string `json:"allowHeaders"`
	ExposeHeaders    []string `json:"exposeHeaders"`
	AllowCredentials bool     `json:"allowCredentials"`
	MaxAge           int      `json:"maxAge"`
}

// JupiterConfig represents Jupiter API configuration
type JupiterConfig struct {
	BaseURL     string        `json:"baseUrl"`
	APIVersion  string        `json:"apiVersion"`
	Timeout     time.Duration `json:"timeout"`
	RetryCount  int           `json:"retryCount"`
	RetryDelay  time.Duration `json:"retryDelay"`
}

// JitoConfig represents Jito configuration
type JitoConfig struct {
	BlockEngineURL string        `json:"blockEngineUrl"`
	TipAccountKey  string        `json:"tipAccountKey"`
	TipAmount      int64         `json:"tipAmount"`
	Timeout        time.Duration `json:"timeout"`
	RetryCount     int           `json:"retryCount"`
	RetryDelay     time.Duration `json:"retryDelay"`
}

// SolanaConfig represents Solana RPC configuration
type SolanaConfig struct {
	RPCURL     string        `json:"rpcUrl"`
	WSUrl      string        `json:"wsUrl"`
	Timeout    time.Duration `json:"timeout"`
	Commitment string        `json:"commitment"`
}

// AppConfig represents application-specific configuration
type AppConfig struct {
	Environment string `json:"environment"`
	LogLevel    string `json:"logLevel"`
	Debug       bool   `json:"debug"`
}

// Load loads configuration from environment variables and .env file
func Load() (*Config, error) {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		fmt.Printf("No .env file found or error loading it: %v\n", err)
	}

	config := &Config{
		Server: ServerConfig{
			Port:            getEnv("SERVER_PORT", "8080"),
			Host:            getEnv("SERVER_HOST", "0.0.0.0"),
			ReadTimeout:     getDurationEnv("SERVER_READ_TIMEOUT", 30*time.Second),
			WriteTimeout:    getDurationEnv("SERVER_WRITE_TIMEOUT", 30*time.Second),
			ShutdownTimeout: getDurationEnv("SERVER_SHUTDOWN_TIMEOUT", 30*time.Second),
			CORS: CORSConfig{
				AllowOrigins:     getSliceEnv("CORS_ALLOW_ORIGINS", []string{"*"}),
				AllowMethods:     getSliceEnv("CORS_ALLOW_METHODS", []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}),
				AllowHeaders:     getSliceEnv("CORS_ALLOW_HEADERS", []string{"Origin", "Content-Type", "Accept", "Authorization"}),
				ExposeHeaders:    getSliceEnv("CORS_EXPOSE_HEADERS", []string{}),
				AllowCredentials: getBoolEnv("CORS_ALLOW_CREDENTIALS", false),
				MaxAge:           getIntEnv("CORS_MAX_AGE", 3600),
			},
		},
		Jupiter: JupiterConfig{
			BaseURL:    getEnv("JUPITER_BASE_URL", "https://quote-api.jup.ag"),
			APIVersion: getEnv("JUPITER_API_VERSION", "v6"),
			Timeout:    getDurationEnv("JUPITER_TIMEOUT", 30*time.Second),
			RetryCount: getIntEnv("JUPITER_RETRY_COUNT", 3),
			RetryDelay: getDurationEnv("JUPITER_RETRY_DELAY", 1*time.Second),
		},
		Jito: JitoConfig{
			BlockEngineURL: getEnv("JITO_BLOCK_ENGINE_URL", "https://mainnet.block-engine.jito.wtf"),
			TipAccountKey:  getEnv("JITO_TIP_ACCOUNT_KEY", ""),
			TipAmount:      getInt64Env("JITO_TIP_AMOUNT", 1000), // 0.001 SOL in lamports
			Timeout:        getDurationEnv("JITO_TIMEOUT", 30*time.Second),
			RetryCount:     getIntEnv("JITO_RETRY_COUNT", 3),
			RetryDelay:     getDurationEnv("JITO_RETRY_DELAY", 1*time.Second),
		},
		Solana: SolanaConfig{
			RPCURL:     getEnv("SOLANA_RPC_URL", "https://api.mainnet-beta.solana.com"),
			WSUrl:      getEnv("SOLANA_WS_URL", "wss://api.mainnet-beta.solana.com/"),
			Timeout:    getDurationEnv("SOLANA_TIMEOUT", 30*time.Second),
			Commitment: getEnv("SOLANA_COMMITMENT", "confirmed"),
		},
		App: AppConfig{
			Environment: getEnv("APP_ENV", "development"),
			LogLevel:    getEnv("LOG_LEVEL", "info"),
			Debug:       getBoolEnv("DEBUG", false),
		},
	}

	// Validate required configuration
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return config, nil
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.Jito.TipAccountKey == "" {
		return fmt.Errorf("JITO_TIP_ACCOUNT_KEY is required")
	}

	if c.Jito.TipAmount <= 0 {
		return fmt.Errorf("JITO_TIP_AMOUNT must be greater than 0")
	}

	return nil
}

// Helper functions for environment variable parsing

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getIntEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getInt64Env(key string, defaultValue int64) int64 {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.ParseInt(value, 10, 64); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getBoolEnv(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

func getDurationEnv(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

func getSliceEnv(key string, defaultValue []string) []string {
	if value := os.Getenv(key); value != "" {
		// Simple implementation: split by comma
		// In production, you might want to use a more sophisticated parser
		return []string{value}
	}
	return defaultValue
}
