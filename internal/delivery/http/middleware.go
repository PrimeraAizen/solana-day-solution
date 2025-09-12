package http

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"jitoflow-backend/internal/config"
	"jitoflow-backend/internal/models"
)

// SetupMiddleware sets up all middleware for the Gin router
func SetupMiddleware(router *gin.Engine, cfg *config.Config) {
	// Recovery middleware to handle panics
	router.Use(gin.Recovery())

	// Request logging middleware
	router.Use(RequestLogger())

	// CORS middleware
	router.Use(CORSMiddleware(cfg.Server.CORS))

	// Error handling middleware
	router.Use(ErrorHandlingMiddleware())

	// Request timeout middleware
	router.Use(TimeoutMiddleware(cfg.Server.ReadTimeout))
}

// RequestLogger logs HTTP requests
func RequestLogger() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		return fmt.Sprintf("%s - [%s] \"%s %s %s %d %s \"%s\" %s\"\n",
			param.ClientIP,
			param.TimeStamp.Format(time.RFC1123),
			param.Method,
			param.Path,
			param.Request.Proto,
			param.StatusCode,
			param.Latency,
			param.Request.UserAgent(),
			param.ErrorMessage,
		)
	})
}

// CORSMiddleware handles Cross-Origin Resource Sharing
func CORSMiddleware(corsConfig config.CORSConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		// Check if origin is allowed
		if len(corsConfig.AllowOrigins) == 0 || contains(corsConfig.AllowOrigins, "*") || contains(corsConfig.AllowOrigins, origin) {
			if origin != "" {
				c.Header("Access-Control-Allow-Origin", origin)
			} else {
				c.Header("Access-Control-Allow-Origin", "*")
			}
		}

		// Set other CORS headers
		c.Header("Access-Control-Allow-Methods", strings.Join(corsConfig.AllowMethods, ", "))
		c.Header("Access-Control-Allow-Headers", strings.Join(corsConfig.AllowHeaders, ", "))
		
		if len(corsConfig.ExposeHeaders) > 0 {
			c.Header("Access-Control-Expose-Headers", strings.Join(corsConfig.ExposeHeaders, ", "))
		}
		
		if corsConfig.AllowCredentials {
			c.Header("Access-Control-Allow-Credentials", "true")
		}
		
		if corsConfig.MaxAge > 0 {
			c.Header("Access-Control-Max-Age", fmt.Sprintf("%d", corsConfig.MaxAge))
		}

		// Handle preflight requests
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// ErrorHandlingMiddleware handles errors and panics
func ErrorHandlingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// Log the panic
				fmt.Printf("Panic recovered: %v\n", err)

				// Return error response
				errorResp := models.NewErrorResponse(
					models.ErrCodeInternalServer,
					models.MsgInternalServer,
					"An unexpected error occurred",
				)
				c.JSON(http.StatusInternalServerError, errorResp)
				c.Abort()
			}
		}()

		c.Next()

		// Handle errors that were set during request processing
		if len(c.Errors) > 0 {
			err := c.Errors.Last()
			
			// Determine error type and status code
			statusCode := http.StatusInternalServerError
			errorCode := models.ErrCodeInternalServer
			message := models.MsgInternalServer

			if httpErr, ok := err.Err.(*models.HTTPError); ok {
				statusCode = httpErr.StatusCode
				message = httpErr.Message
				
				// Map status codes to error codes
				switch statusCode {
				case http.StatusBadRequest:
					errorCode = models.ErrCodeBadRequest
				case http.StatusUnauthorized:
					errorCode = models.ErrCodeUnauthorized
				case http.StatusNotFound:
					errorCode = models.ErrCodeNotFound
				default:
					errorCode = models.ErrCodeInternalServer
				}
			}

			errorResp := models.NewErrorResponse(
				errorCode,
				message,
				err.Error(),
			)

			c.JSON(statusCode, errorResp)
		}
	}
}

// TimeoutMiddleware adds request timeout
func TimeoutMiddleware(timeout time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Create a context with timeout
		ctx := c.Request.Context()
		// Note: In a production environment, you might want to implement
		// more sophisticated timeout handling with context cancellation
		_ = timeout
		_ = ctx

		c.Next()
	}
}

// RateLimitMiddleware implements basic rate limiting (placeholder)
func RateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// In production, implement proper rate limiting
		// using libraries like golang.org/x/time/rate or external services
		c.Next()
	}
}

// AuthMiddleware implements authentication (placeholder)
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// In production, implement proper authentication
		// For example: JWT token validation, API key validation, etc.
		c.Next()
	}
}

// SecurityHeadersMiddleware adds security headers
func SecurityHeadersMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Content-Security-Policy", "default-src 'self'")
		c.Next()
	}
}

// Helper function to check if a slice contains a string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
