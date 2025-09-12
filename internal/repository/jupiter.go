package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"jitoflow-backend/internal/config"
	"jitoflow-backend/internal/models"
)

// JupiterRepository handles Jupiter API interactions
type JupiterRepository interface {
	GetQuote(ctx context.Context, req *models.JupiterQuoteRequest) (*models.JupiterQuoteResponse, error)
	GetSwapTransaction(ctx context.Context, req *models.JupiterSwapRequest) (*models.JupiterSwapResponse, error)
}

type jupiterRepository struct {
	client *http.Client
	config *config.JupiterConfig
}

// NewJupiterRepository creates a new Jupiter repository
func NewJupiterRepository(cfg *config.JupiterConfig) JupiterRepository {
	return &jupiterRepository{
		client: &http.Client{
			Timeout: cfg.Timeout,
		},
		config: cfg,
	}
}

// GetQuote gets a quote from Jupiter API
func (r *jupiterRepository) GetQuote(ctx context.Context, req *models.JupiterQuoteRequest) (*models.JupiterQuoteResponse, error) {
	// Build URL with query parameters
	baseURL := fmt.Sprintf("%s/%s/quote", r.config.BaseURL, r.config.APIVersion)
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse URL: %w", err)
	}

	// Add query parameters
	query := u.Query()
	query.Set("inputMint", req.InputMint)
	query.Set("outputMint", req.OutputMint)
	query.Set("amount", req.Amount)

	if req.SlippageBps != "" {
		query.Set("slippageBps", req.SlippageBps)
	}
	if req.SwapMode != "" {
		query.Set("swapMode", req.SwapMode)
	}
	if req.DexExclude != "" {
		query.Set("dexExclude", req.DexExclude)
	}
	if req.OnlyDirectRoutes != "" {
		query.Set("onlyDirectRoutes", req.OnlyDirectRoutes)
	}
	if req.AsLegacyTransaction != "" {
		query.Set("asLegacyTransaction", req.AsLegacyTransaction)
	}
	if req.PlatformFeeBps != "" {
		query.Set("platformFeeBps", req.PlatformFeeBps)
	}
	if req.MaxAccounts != "" {
		query.Set("maxAccounts", req.MaxAccounts)
	}
	if req.QuoteType != "" {
		query.Set("quoteType", req.QuoteType)
	}

	u.RawQuery = query.Encode()

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Content-Type", "application/json")

	// Execute request with retry logic
	var resp *http.Response
	var lastErr error

	for attempt := 0; attempt <= r.config.RetryCount; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(r.config.RetryDelay):
			}
		}

		resp, lastErr = r.client.Do(httpReq)
		if lastErr == nil && resp.StatusCode < 500 {
			break
		}
		if resp != nil {
			resp.Body.Close()
		}
	}

	if lastErr != nil {
		return nil, fmt.Errorf("failed to execute request after %d attempts: %w", r.config.RetryCount+1, lastErr)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Handle non-2xx status codes
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("Jupiter API error: status %d, body: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var quoteResp models.JupiterQuoteResponse
	if err := json.Unmarshal(body, &quoteResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &quoteResp, nil
}

// GetSwapTransaction gets a swap transaction from Jupiter API
func (r *jupiterRepository) GetSwapTransaction(ctx context.Context, req *models.JupiterSwapRequest) (*models.JupiterSwapResponse, error) {
	// Build URL
	swapURL := fmt.Sprintf("%s/%s/swap", r.config.BaseURL, r.config.APIVersion)

	// Marshal request body
	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, swapURL, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Content-Type", "application/json")

	// Execute request with retry logic
	var resp *http.Response
	var lastErr error

	for attempt := 0; attempt <= r.config.RetryCount; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(r.config.RetryDelay):
			}
		}

		resp, lastErr = r.client.Do(httpReq)
		if lastErr == nil && resp.StatusCode < 500 {
			break
		}
		if resp != nil {
			resp.Body.Close()
		}
	}

	if lastErr != nil {
		return nil, fmt.Errorf("failed to execute request after %d attempts: %w", r.config.RetryCount+1, lastErr)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Handle non-2xx status codes
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("Jupiter API error: status %d, body: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var swapResp models.JupiterSwapResponse
	if err := json.Unmarshal(body, &swapResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &swapResp, nil
}
