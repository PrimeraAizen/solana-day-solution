package repository

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/system"
	
	"jitoflow-backend/internal/config"
	"jitoflow-backend/internal/models"
)

// JitoRepository handles Jito Block Engine interactions
type JitoRepository interface {
	SubmitBundle(ctx context.Context, req *models.JitoBundleRequest) (*models.JitoBundleResponse, error)
	CreateTipTransaction(ctx context.Context, tipAccount solana.PrivateKey, tipAmount uint64, recentBlockhash solana.Hash) (*solana.Transaction, error)
}

type jitoRepository struct {
	client     *http.Client
	config     *config.JitoConfig
	tipAccount solana.PrivateKey
}

// NewJitoRepository creates a new Jito repository
func NewJitoRepository(cfg *config.JitoConfig) (JitoRepository, error) {
	// Decode the tip account private key
	tipAccountBytes, err := base64.StdEncoding.DecodeString(cfg.TipAccountKey)
	if err != nil {
		return nil, fmt.Errorf("failed to decode tip account key: %w", err)
	}

	tipAccount := solana.PrivateKey(tipAccountBytes)

	return &jitoRepository{
		client: &http.Client{
			Timeout: cfg.Timeout,
		},
		config:     cfg,
		tipAccount: tipAccount,
	}, nil
}

// SubmitBundle submits a bundle to Jito Block Engine
func (r *jitoRepository) SubmitBundle(ctx context.Context, req *models.JitoBundleRequest) (*models.JitoBundleResponse, error) {
	// Deserialize the user's transaction
	userTxBytes, err := base64.StdEncoding.DecodeString(req.SignedTransaction)
	if err != nil {
		return nil, fmt.Errorf("failed to decode user transaction: %w", err)
	}

	userTx, err := solana.TransactionFromBytes(userTxBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to deserialize user transaction: %w", err)
	}

	// Get recent blockhash for tip transaction
	// Note: In a real implementation, you would fetch this from Solana RPC
	// For now, we'll use the blockhash from the user's transaction
	recentBlockhash := userTx.Message.RecentBlockhash

	// Create tip transaction
	tipTx, err := r.CreateTipTransaction(ctx, r.tipAccount, uint64(r.config.TipAmount), recentBlockhash)
	if err != nil {
		return nil, fmt.Errorf("failed to create tip transaction: %w", err)
	}

	// Serialize transactions for bundle
	userTxSerialized, err := userTx.MarshalBinary()
	if err != nil {
		return nil, fmt.Errorf("failed to serialize user transaction: %w", err)
	}

	tipTxSerialized, err := tipTx.MarshalBinary()
	if err != nil {
		return nil, fmt.Errorf("failed to serialize tip transaction: %w", err)
	}

	// Create bundle payload
	bundle := models.Bundle{
		Transactions: []string{
			base64.StdEncoding.EncodeToString(userTxSerialized),
			base64.StdEncoding.EncodeToString(tipTxSerialized),
		},
	}

	// Marshal bundle
	bundleBytes, err := json.Marshal(bundle)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal bundle: %w", err)
	}

	// Submit bundle to Jito Block Engine
	bundleURL := fmt.Sprintf("%s/api/v1/bundles", r.config.BlockEngineURL)

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, bundleURL, bytes.NewBuffer(bundleBytes))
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
		// Try to parse error response
		var jitoErr models.JitoErrorResponse
		if json.Unmarshal(body, &jitoErr) == nil {
			return nil, fmt.Errorf("Jito API error: %s - %s", jitoErr.Error, jitoErr.Message)
		}
		return nil, fmt.Errorf("Jito API error: status %d, body: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var bundleResp models.JitoBundleResponse
	if err := json.Unmarshal(body, &bundleResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &bundleResp, nil
}

// CreateTipTransaction creates a tip transaction to be included in the bundle
func (r *jitoRepository) CreateTipTransaction(ctx context.Context, tipAccount solana.PrivateKey, tipAmount uint64, recentBlockhash solana.Hash) (*solana.Transaction, error) {
	// Get the public key of the tip account
	tipPublicKey := tipAccount.PublicKey()

	// Define Jito tip accounts (these are the actual tip accounts used by Jito)
	jitoTipAccounts := []solana.PublicKey{
		solana.MustPublicKeyFromBase58("96gYZGLnJYVFmbjzopPSU6QiEV5fGqZNyN9nmNhvrZU5"),
		solana.MustPublicKeyFromBase58("HFqU5x63VTqvQss8hp11i4wVV8bD44PvwucfZ2bU7gRe"),
		solana.MustPublicKeyFromBase58("Cw8CFyM9FkoMi7K7Crf6HNQqf4uEMzpKw6QNghXLvLkY"),
		solana.MustPublicKeyFromBase58("ADaUMid9yfUytqMBgopwjb2DTLSokTSzL1zt6iGPaS49"),
		solana.MustPublicKeyFromBase58("DfXygSm4jCyNCybVYYK6DwvWqjKee8pbDmJGcLWNDXjh"),
		solana.MustPublicKeyFromBase58("ADuUkR4vqLUMWXxW9gh6D6L8pMSawimctcNZ5pGwDcEt"),
		solana.MustPublicKeyFromBase58("DttWaMuVvTiduZRnguLF7jNxTgiMBZ1hyAumKUiL2KRL"),
		solana.MustPublicKeyFromBase58("3AVi9Tg9Uo68tJfuvoKvqKNWKkC5wPdSSdeBnizKZ6jT"),
	}

	// Select a tip account (you can implement logic to select the best one)
	selectedTipAccount := jitoTipAccounts[0]

	// Create transfer instruction
	transferInstruction := system.NewTransferInstruction(
		tipAmount,
		tipPublicKey,
		selectedTipAccount,
	).Build()

	// Create transaction
	tx, err := solana.NewTransaction(
		[]solana.Instruction{transferInstruction},
		recentBlockhash,
		solana.TransactionPayer(tipPublicKey),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	// Sign the transaction
	_, err = tx.Sign(func(key solana.PublicKey) *solana.PrivateKey {
		if key.Equals(tipPublicKey) {
			return &tipAccount
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to sign transaction: %w", err)
	}

	return tx, nil
}
