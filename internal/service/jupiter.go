package service

import (
	"context"
	"fmt"

	"jitoflow-backend/internal/models"
	"jitoflow-backend/internal/repository"
)

// JupiterService provides business logic for Jupiter API interactions
type JupiterService interface {
	GetQuote(ctx context.Context, req *models.JupiterQuoteRequest) (*models.JupiterQuoteResponse, error)
	GetSwapTransaction(ctx context.Context, req *models.JupiterSwapRequest) (*models.JupiterSwapResponse, error)
	ValidateQuoteRequest(req *models.JupiterQuoteRequest) error
	ValidateSwapRequest(req *models.JupiterSwapRequest) error
}

type jupiterService struct {
	jupiterRepo repository.JupiterRepository
}

// NewJupiterService creates a new Jupiter service
func NewJupiterService(jupiterRepo repository.JupiterRepository) JupiterService {
	return &jupiterService{
		jupiterRepo: jupiterRepo,
	}
}

// GetQuote gets a quote from Jupiter API with validation
func (s *jupiterService) GetQuote(ctx context.Context, req *models.JupiterQuoteRequest) (*models.JupiterQuoteResponse, error) {
	// Validate request
	if err := s.ValidateQuoteRequest(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Get quote from repository
	quote, err := s.jupiterRepo.GetQuote(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get quote: %w", err)
	}

	// Additional business logic can be added here
	// For example: logging, metrics, caching, etc.

	return quote, nil
}

// GetSwapTransaction gets a swap transaction from Jupiter API with validation
func (s *jupiterService) GetSwapTransaction(ctx context.Context, req *models.JupiterSwapRequest) (*models.JupiterSwapResponse, error) {
	// Validate request
	if err := s.ValidateSwapRequest(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Get swap transaction from repository
	swapTx, err := s.jupiterRepo.GetSwapTransaction(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get swap transaction: %w", err)
	}

	// Additional business logic can be added here
	// For example: logging, metrics, transaction analysis, etc.

	return swapTx, nil
}

// ValidateQuoteRequest validates the quote request parameters
func (s *jupiterService) ValidateQuoteRequest(req *models.JupiterQuoteRequest) error {
	if req == nil {
		return fmt.Errorf("request cannot be nil")
	}

	if req.InputMint == "" {
		return fmt.Errorf("inputMint is required")
	}

	if req.OutputMint == "" {
		return fmt.Errorf("outputMint is required")
	}

	if req.Amount == "" {
		return fmt.Errorf("amount is required")
	}

	// Validate that input and output mints are different
	if req.InputMint == req.OutputMint {
		return fmt.Errorf("inputMint and outputMint cannot be the same")
	}

	// Additional validation can be added here
	// For example: validate mint addresses format, amount format, etc.

	return nil
}

// ValidateSwapRequest validates the swap request parameters
func (s *jupiterService) ValidateSwapRequest(req *models.JupiterSwapRequest) error {
	if req == nil {
		return fmt.Errorf("request cannot be nil")
	}

	if req.UserPublicKey == "" {
		return fmt.Errorf("userPublicKey is required")
	}

	// Validate quote response
	if req.QuoteResponse.InputMint == "" {
		return fmt.Errorf("quoteResponse.inputMint is required")
	}

	if req.QuoteResponse.OutputMint == "" {
		return fmt.Errorf("quoteResponse.outputMint is required")
	}

	if req.QuoteResponse.InAmount == "" {
		return fmt.Errorf("quoteResponse.inAmount is required")
	}

	if req.QuoteResponse.OutAmount == "" {
		return fmt.Errorf("quoteResponse.outAmount is required")
	}

	if len(req.QuoteResponse.RoutePlan) == 0 {
		return fmt.Errorf("quoteResponse.routePlan cannot be empty")
	}

	// Additional validation can be added here
	// For example: validate public key format, route plan validity, etc.

	return nil
}
