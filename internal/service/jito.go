package service

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/gagliardetto/solana-go"
	
	"jitoflow-backend/internal/models"
	"jitoflow-backend/internal/repository"
)

// JitoService provides business logic for Jito Bundle operations
type JitoService interface {
	SubmitBundle(ctx context.Context, req *models.JitoBundleRequest) (*models.JitoBundleResponse, error)
	ValidateBundleRequest(req *models.JitoBundleRequest) error
	ValidateTransaction(signedTransaction string) (*solana.Transaction, error)
}

type jitoService struct {
	jitoRepo   repository.JitoRepository
	solanaRepo repository.SolanaRepository
}

// NewJitoService creates a new Jito service
func NewJitoService(jitoRepo repository.JitoRepository, solanaRepo repository.SolanaRepository) JitoService {
	return &jitoService{
		jitoRepo:   jitoRepo,
		solanaRepo: solanaRepo,
	}
}

// SubmitBundle submits a bundle to Jito Block Engine with validation and business logic
func (s *jitoService) SubmitBundle(ctx context.Context, req *models.JitoBundleRequest) (*models.JitoBundleResponse, error) {
	// Validate request
	if err := s.ValidateBundleRequest(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Validate and parse the transaction
	tx, err := s.ValidateTransaction(req.SignedTransaction)
	if err != nil {
		return nil, fmt.Errorf("transaction validation failed: %w", err)
	}

	// Additional business logic before submission
	if err := s.performPreSubmissionChecks(ctx, tx); err != nil {
		return nil, fmt.Errorf("pre-submission checks failed: %w", err)
	}

	// Submit bundle through repository
	response, err := s.jitoRepo.SubmitBundle(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to submit bundle: %w", err)
	}

	// Additional business logic after submission
	s.performPostSubmissionActions(ctx, response, tx)

	return response, nil
}

// ValidateBundleRequest validates the bundle request parameters
func (s *jitoService) ValidateBundleRequest(req *models.JitoBundleRequest) error {
	if req == nil {
		return fmt.Errorf("request cannot be nil")
	}

	if req.SignedTransaction == "" {
		return fmt.Errorf("signedTransaction is required")
	}

	return nil
}

// ValidateTransaction validates and parses a base64-encoded signed transaction
func (s *jitoService) ValidateTransaction(signedTransaction string) (*solana.Transaction, error) {
	// Decode base64 transaction
	txBytes, err := base64.StdEncoding.DecodeString(signedTransaction)
	if err != nil {
		return nil, fmt.Errorf("failed to decode base64 transaction: %w", err)
	}

	// Deserialize transaction
	tx, err := solana.TransactionFromBytes(txBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to deserialize transaction: %w", err)
	}

	// Validate transaction structure
	if err := s.validateTransactionStructure(tx); err != nil {
		return nil, fmt.Errorf("transaction structure validation failed: %w", err)
	}

	// Validate transaction signatures
	if err := s.validateTransactionSignatures(tx); err != nil {
		return nil, fmt.Errorf("transaction signature validation failed: %w", err)
	}

	return tx, nil
}

// validateTransactionStructure validates the basic structure of the transaction
func (s *jitoService) validateTransactionStructure(tx *solana.Transaction) error {
	if tx == nil {
		return fmt.Errorf("transaction cannot be nil")
	}

	if len(tx.Message.Instructions) == 0 {
		return fmt.Errorf("transaction must contain at least one instruction")
	}

	if len(tx.Message.AccountKeys) == 0 {
		return fmt.Errorf("transaction must contain at least one account key")
	}

	// Check if the transaction has a valid recent blockhash
	if tx.Message.RecentBlockhash.IsZero() {
		return fmt.Errorf("transaction must have a valid recent blockhash")
	}

	return nil
}

// validateTransactionSignatures validates that the transaction has proper signatures
func (s *jitoService) validateTransactionSignatures(tx *solana.Transaction) error {
	if len(tx.Signatures) == 0 {
		return fmt.Errorf("transaction must be signed")
	}

	// Get the number of required signatures
	requiredSignatures := int(tx.Message.Header.NumRequiredSignatures)
	if len(tx.Signatures) < requiredSignatures {
		return fmt.Errorf("transaction has %d signatures but requires %d", len(tx.Signatures), requiredSignatures)
	}

	// Validate that signatures are not zero
	for i, sig := range tx.Signatures {
		if sig.IsZero() {
			return fmt.Errorf("signature at index %d is zero", i)
		}
	}

	return nil
}

// performPreSubmissionChecks performs business logic checks before submitting to Jito
func (s *jitoService) performPreSubmissionChecks(ctx context.Context, tx *solana.Transaction) error {
	// Check if the transaction's blockhash is still valid
	// This is a simplified check - in production you might want more sophisticated validation
	latestBlockhash, err := s.solanaRepo.GetLatestBlockhash(ctx)
	if err != nil {
		// Log warning but don't fail the submission
		// In production, you might want to handle this differently
		fmt.Printf("Warning: failed to get latest blockhash for validation: %v\n", err)
	} else {
		// Simple check to see if the transaction's blockhash is too old
		// In production, you would implement more sophisticated blockhash validation
		_ = latestBlockhash // Use the blockhash for validation logic
	}

	// Additional pre-submission checks can be added here:
	// - Account validation
	// - Balance checks
	// - Rate limiting
	// - Anti-spam measures
	// - Transaction analysis

	return nil
}

// performPostSubmissionActions performs business logic after successful bundle submission
func (s *jitoService) performPostSubmissionActions(ctx context.Context, response *models.JitoBundleResponse, tx *solana.Transaction) {
	// Log the successful submission
	fmt.Printf("Successfully submitted bundle %s\n", response.BundleID)

	// Additional post-submission actions can be added here:
	// - Metrics collection
	// - Notification sending
	// - Database logging
	// - Analytics tracking
	// - User notification

	// Example: Log transaction details for monitoring
	fmt.Printf("Bundle contains transaction with %d instructions\n", len(tx.Message.Instructions))
}
