package repository

import (
	"context"
	"errors"
	"indexer/internal/model"

	"gorm.io/gorm"
)

type BlockRepository interface {
	GetBlockByHash(ctx context.Context, chain model.ChainType, hash string) (*model.Block, error)
	GetBlockByHeight(ctx context.Context, chain model.ChainType, height uint64) (*model.Block, error)
	GetLatestBlocks(ctx context.Context, chain model.ChainType, limit int, offset int) ([]model.Block, error)
}

type blockRepository struct {
	db *gorm.DB
}

func NewBlockRepository(db *gorm.DB) BlockRepository {
	return &blockRepository{db: db}
}

func (r *blockRepository) GetBlockByHash(ctx context.Context, chain model.ChainType, hash string) (*model.Block, error) {
	var block model.Block
	if err := r.db.WithContext(ctx).Where("chain = ? AND hash = ?", chain, hash).First(&block).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // Return nil if not found, let service handle 404
		}
		return nil, err
	}
	return &block, nil
}

func (r *blockRepository) GetBlockByHeight(ctx context.Context, chain model.ChainType, height uint64) (*model.Block, error) {
	var block model.Block
	if err := r.db.WithContext(ctx).Where("chain = ? AND height = ?", chain, height).First(&block).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &block, nil
}

func (r *blockRepository) GetLatestBlocks(ctx context.Context, chain model.ChainType, limit int, offset int) ([]model.Block, error) {
	var blocks []model.Block
	query := r.db.WithContext(ctx).Order("height desc").Offset(offset)
	if limit > 0 {
		query = query.Limit(limit)
	}
	if chain != "" {
		query = query.Where("chain = ?", chain)
	}
	if err := query.Find(&blocks).Error; err != nil {
		return nil, err
	}
	return blocks, nil
}
