package service

import (
	"context"
	"fmt"
	"indexer/internal/model"
	"indexer/internal/repository"
)

type BlockService interface {
	GetBlockByHash(ctx context.Context, chain string, hash string) (*model.Block, error)
	GetBlockByHeight(ctx context.Context, chain string, height uint64) (*model.Block, error)
	GetLatestBlocks(ctx context.Context, chain string, limit int, offset int) ([]model.Block, error)
}

type blockService struct {
	repo repository.BlockRepository
}

func NewBlockService(repo repository.BlockRepository) BlockService {
	return &blockService{repo: repo}
}

func (s *blockService) GetBlockByHash(ctx context.Context, chain string, hash string) (*model.Block, error) {
	c := model.ChainType(chain)
	if c != model.ChainBTC && c != model.ChainETH {
		return nil, fmt.Errorf("invalid chain: %s", chain)
	}

	return s.repo.GetBlockByHash(ctx, c, hash)
}

func (s *blockService) GetBlockByHeight(ctx context.Context, chain string, height uint64) (*model.Block, error) {
	c := model.ChainType(chain)
	if c != model.ChainBTC && c != model.ChainETH {
		return nil, fmt.Errorf("invalid chain: %s", chain)
	}

	return s.repo.GetBlockByHeight(ctx, c, height)
}

func (s *blockService) GetLatestBlocks(ctx context.Context, chain string, limit int, offset int) ([]model.Block, error) {
	c := model.ChainType(chain)
	// Allow empty chain for global list
	if chain != "" {
		if c != model.ChainBTC && c != model.ChainETH {
			return nil, fmt.Errorf("invalid chain: %s", chain)
		}
	}

	return s.repo.GetLatestBlocks(ctx, c, limit, offset)
}
