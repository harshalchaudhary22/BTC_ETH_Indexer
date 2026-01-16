package service

import (
	"context"
	"fmt"
	"indexer/internal/model"
	"indexer/internal/repository"
)

type TransactionService interface {
	GetTransactionByHash(ctx context.Context, chain string, hash string) (*model.Transaction, error)
	ListTransactionsByBlock(ctx context.Context, chain string, blockHash string) ([]*model.Transaction, error)
	GetLatestTransactions(ctx context.Context, chain string, limit int, offset int) ([]*model.Transaction, error)
}

type transactionService struct {
	repo repository.TransactionRepository
}

func NewTransactionService(repo repository.TransactionRepository) TransactionService {
	return &transactionService{repo: repo}
}

func (s *transactionService) GetTransactionByHash(ctx context.Context, chain string, hash string) (*model.Transaction, error) {
	c := model.ChainType(chain)
	if c != model.ChainBTC && c != model.ChainETH {
		return nil, fmt.Errorf("invalid chain: %s", chain)
	}

	return s.repo.GetTransactionByHash(ctx, c, hash)
}

func (s *transactionService) ListTransactionsByBlock(ctx context.Context, chain string, blockHash string) ([]*model.Transaction, error) {
	c := model.ChainType(chain)
	if c != model.ChainBTC && c != model.ChainETH {
		return nil, fmt.Errorf("invalid chain: %s", chain)
	}

	return s.repo.ListTransactionsByBlock(ctx, c, blockHash)
}

func (s *transactionService) GetLatestTransactions(ctx context.Context, chain string, limit int, offset int) ([]*model.Transaction, error) {
	c := model.ChainType(chain)
	// Allow empty chain for global list
	if chain != "" {
		if c != model.ChainBTC && c != model.ChainETH {
			return nil, fmt.Errorf("invalid chain: %s", chain)
		}
	}

	return s.repo.GetLatestTransactions(ctx, c, limit, offset)
}
