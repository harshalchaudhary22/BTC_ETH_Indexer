package repository

import (
	"context"
	"errors"
	"indexer/internal/model"

	"gorm.io/gorm"
)

type TransactionRepository interface {
	GetTransactionByHash(ctx context.Context, chain model.ChainType, hash string) (*model.Transaction, error)
	ListTransactionsByBlock(ctx context.Context, chain model.ChainType, blockHash string) ([]*model.Transaction, error)
	GetLatestTransactions(ctx context.Context, chain model.ChainType, limit int, offset int) ([]*model.Transaction, error)
}

type transactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) TransactionRepository {
	return &transactionRepository{db: db}
}

func (r *transactionRepository) GetTransactionByHash(ctx context.Context, chain model.ChainType, hash string) (*model.Transaction, error) {
	var tx model.Transaction
	if err := r.db.WithContext(ctx).Where("chain = ? AND hash = ?", chain, hash).First(&tx).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &tx, nil
}

func (r *transactionRepository) ListTransactionsByBlock(ctx context.Context, chain model.ChainType, blockHash string) ([]*model.Transaction, error) {
	var txs []*model.Transaction
	if err := r.db.WithContext(ctx).Where("chain = ? AND block_hash = ?", chain, blockHash).Find(&txs).Error; err != nil {
		return nil, err
	}
	// GORM Find returns empty list if no records, which is fine
	return txs, nil
}

func (r *transactionRepository) GetLatestTransactions(ctx context.Context, chain model.ChainType, limit int, offset int) ([]*model.Transaction, error) {
	var txs []*model.Transaction
	query := r.db.WithContext(ctx).Order("created_at desc").Offset(offset)
	if limit > 0 {
		query = query.Limit(limit)
	}
	if chain != "" {
		query = query.Where("chain = ?", chain)
	}
	if err := query.Find(&txs).Error; err != nil {
		return nil, err
	}
	return txs, nil
}
