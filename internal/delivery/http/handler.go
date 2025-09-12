package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"jitoflow-backend/internal/models"
	"jitoflow-backend/internal/service"
)

// Handler represents the HTTP handler for the API
type Handler struct {
	jupiterService service.JupiterService
	jitoService    service.JitoService
}

// NewHandler creates a new HTTP handler
func NewHandler(jupiterService service.JupiterService, jitoService service.JitoService) *Handler {
	return &Handler{
		jupiterService: jupiterService,
		jitoService:    jitoService,
	}
}

// SetupRoutes sets up the HTTP routes
func (h *Handler) SetupRoutes(router *gin.Engine) {
	// API group
	api := router.Group("/api")
	{
		// Health check endpoint
		api.GET("/health", h.HealthCheck)

		// Jupiter endpoints
		api.GET("/quote", h.GetQuote)
		api.POST("/swap-transaction", h.GetSwapTransaction)

		// Jito endpoint
		api.POST("/submit_bundle", h.SubmitBundle)
	}
}

// HealthCheck handles health check requests
func (h *Handler) HealthCheck(c *gin.Context) {
	health := &models.Health{
		Status:    "healthy",
		Timestamp: "2024-01-01T00:00:00Z", // In production, use actual timestamp
		Services: map[string]string{
			"jupiter": "healthy",
			"jito":    "healthy",
			"solana":  "healthy",
		},
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(health))
}

// GetQuote handles GET /api/quote requests
func (h *Handler) GetQuote(c *gin.Context) {
	var req models.JupiterQuoteRequest

	// Bind query parameters to request struct
	if err := c.ShouldBindQuery(&req); err != nil {
		errorResp := models.NewErrorResponse(
			models.ErrCodeValidation,
			models.MsgValidation,
			err.Error(),
		)
		c.JSON(http.StatusBadRequest, errorResp)
		return
	}

	// Call service
	quote, err := h.jupiterService.GetQuote(c.Request.Context(), &req)
	if err != nil {
		errorResp := models.NewErrorResponse(
			models.ErrCodeJupiterAPI,
			models.MsgJupiterAPI,
			err.Error(),
		)
		c.JSON(http.StatusInternalServerError, errorResp)
		return
	}

	// Return success response
	c.JSON(http.StatusOK, models.NewSuccessResponse(quote))
}

// GetSwapTransaction handles POST /api/swap-transaction requests
func (h *Handler) GetSwapTransaction(c *gin.Context) {
	var req models.JupiterSwapRequest

	// Bind JSON request body to request struct
	if err := c.ShouldBindJSON(&req); err != nil {
		errorResp := models.NewErrorResponse(
			models.ErrCodeValidation,
			models.MsgValidation,
			err.Error(),
		)
		c.JSON(http.StatusBadRequest, errorResp)
		return
	}

	// Call service
	swapTx, err := h.jupiterService.GetSwapTransaction(c.Request.Context(), &req)
	if err != nil {
		errorResp := models.NewErrorResponse(
			models.ErrCodeJupiterAPI,
			models.MsgJupiterAPI,
			err.Error(),
		)
		c.JSON(http.StatusInternalServerError, errorResp)
		return
	}

	// Return success response
	c.JSON(http.StatusOK, models.NewSuccessResponse(swapTx))
}

// SubmitBundle handles POST /api/submit_bundle requests
func (h *Handler) SubmitBundle(c *gin.Context) {
	var req models.JitoBundleRequest

	// Bind JSON request body to request struct
	if err := c.ShouldBindJSON(&req); err != nil {
		errorResp := models.NewErrorResponse(
			models.ErrCodeValidation,
			models.MsgValidation,
			err.Error(),
		)
		c.JSON(http.StatusBadRequest, errorResp)
		return
	}

	// Call service
	bundleResp, err := h.jitoService.SubmitBundle(c.Request.Context(), &req)
	if err != nil {
		errorResp := models.NewErrorResponse(
			models.ErrCodeJitoAPI,
			models.MsgJitoAPI,
			err.Error(),
		)
		c.JSON(http.StatusInternalServerError, errorResp)
		return
	}

	// Return success response
	c.JSON(http.StatusOK, models.NewSuccessResponse(bundleResp))
}
