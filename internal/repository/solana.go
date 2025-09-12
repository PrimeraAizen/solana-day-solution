package repository

import (
	"context"
	"fmt"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	
	"jitoflow-backend/internal/config"
)

// SolanaRepository handles Solana RPC interactions
type SolanaRepository interface {
	GetRecentBlockhash(ctx context.Context) (*solana.Hash, error)
	GetLatestBlockhash(ctx context.Context) (*rpc.GetLatestBlockhashResult, error)
	SendTransaction(ctx context.Context, tx *solana.Transaction) (solana.Signature, error)
	GetTransactionStatus(ctx context.Context, signature solana.Signature) (*rpc.GetTransactionResult, error)
	GetAccountInfo(ctx context.Context, account solana.PublicKey) (*rpc.GetAccountInfoResult, error)
}

type solanaRepository struct {
	client *rpc.Client
	config *config.SolanaConfig
}

// NewSolanaRepository creates a new Solana repository
func NewSolanaRepository(cfg *config.SolanaConfig) SolanaRepository {
	client := rpc.New(cfg.RPCURL)
	
	return &solanaRepository{
		client: client,
		config: cfg,
	}
}

// GetRecentBlockhash gets a recent blockhash from Solana
func (r *solanaRepository) GetRecentBlockhash(ctx context.Context) (*solana.Hash, error) {
	// Create a context with timeout
	ctx, cancel := context.WithTimeout(ctx, r.config.Timeout)
	defer cancel()

	commitment := rpc.CommitmentConfirmed
	if r.config.Commitment == "finalized" {
		commitment = rpc.CommitmentFinalized
	} else if r.config.Commitment == "processed" {
		commitment = rpc.CommitmentProcessed
	}

	result, err := r.client.GetRecentBlockhash(ctx, commitment)
	if err != nil {
		return nil, fmt.Errorf("failed to get recent blockhash: %w", err)
	}

	return &result.Value.Blockhash, nil
}

// GetLatestBlockhash gets the latest blockhash from Solana
func (r *solanaRepository) GetLatestBlockhash(ctx context.Context) (*rpc.GetLatestBlockhashResult, error) {
	// Create a context with timeout
	ctx, cancel := context.WithTimeout(ctx, r.config.Timeout)
	defer cancel()

	commitment := rpc.CommitmentConfirmed
	if r.config.Commitment == "finalized" {
		commitment = rpc.CommitmentFinalized
	} else if r.config.Commitment == "processed" {
		commitment = rpc.CommitmentProcessed
	}

	result, err := r.client.GetLatestBlockhash(ctx, commitment)
	if err != nil {
		return nil, fmt.Errorf("failed to get latest blockhash: %w", err)
	}

	return result, nil
}

// SendTransaction sends a transaction to Solana
func (r *solanaRepository) SendTransaction(ctx context.Context, tx *solana.Transaction) (solana.Signature, error) {
	// Create a context with timeout
	ctx, cancel := context.WithTimeout(ctx, r.config.Timeout)
	defer cancel()

	opts := rpc.TransactionOpts{
		SkipPreflight:       false,
		PreflightCommitment: rpc.CommitmentConfirmed,
	}

	signature, err := r.client.SendTransactionWithOpts(ctx, tx, opts)
	if err != nil {
		return solana.Signature{}, fmt.Errorf("failed to send transaction: %w", err)
	}

	return signature, nil
}

// GetTransactionStatus gets the status of a transaction
func (r *solanaRepository) GetTransactionStatus(ctx context.Context, signature solana.Signature) (*rpc.GetTransactionResult, error) {
	// Create a context with timeout
	ctx, cancel := context.WithTimeout(ctx, r.config.Timeout)
	defer cancel()

	commitment := rpc.CommitmentConfirmed
	if r.config.Commitment == "finalized" {
		commitment = rpc.CommitmentFinalized
	}

	opts := &rpc.GetTransactionOpts{
		Commitment: commitment,
		Encoding:   solana.EncodingJSON,
	}

	result, err := r.client.GetTransaction(ctx, signature, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction status: %w", err)
	}

	return result, nil
}

// GetAccountInfo gets account information from Solana
func (r *solanaRepository) GetAccountInfo(ctx context.Context, account solana.PublicKey) (*rpc.GetAccountInfoResult, error) {
	// Create a context with timeout
	ctx, cancel := context.WithTimeout(ctx, r.config.Timeout)
	defer cancel()

	commitment := rpc.CommitmentConfirmed
	if r.config.Commitment == "finalized" {
		commitment = rpc.CommitmentFinalized
	} else if r.config.Commitment == "processed" {
		commitment = rpc.CommitmentProcessed
	}

	opts := &rpc.GetAccountInfoOpts{
		Commitment: commitment,
		Encoding:   solana.EncodingJSON,
	}

	result, err := r.client.GetAccountInfoWithOpts(ctx, account, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to get account info: %w", err)
	}

	return result, nil
}
