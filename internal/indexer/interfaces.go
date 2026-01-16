package indexer

import (
	"context"
	"indexer/internal/model"
)

// Repository defines the storage interface
type Repository interface {
	SaveBlock(ctx context.Context, block *model.Block) error
	SaveTransaction(ctx context.Context, tx *model.Transaction) error
	GetLastIndexedHeight(ctx context.Context, chain model.ChainType) (uint64, error)
	UpdateLastIndexedHeight(ctx context.Context, chain model.ChainType, height uint64) error
	// Helper to save both atomically if needed
	SaveBlockAndTransactions(ctx context.Context, block *model.Block, txs []*model.Transaction) error
}

// BTCClientI defines the interface for Bitcoin interactions
type BTCClientI interface {
	GetBlockCount(ctx context.Context) (uint64, error)
	GetBlockHash(ctx context.Context, height uint64) (string, error)
	GetBlock(ctx context.Context, hash string) (*model.Block, []*model.Transaction, error)
}

// ETHClientI defines the interface for Ethereum interactions
type ETHClientI interface {
	GetBlockNumber(ctx context.Context) (uint64, error)
	GetBlockByNumber(ctx context.Context, height uint64) (*model.Block, []*model.Transaction, error)
}

// Indexer defines the common interface for blockchain indexers
type Indexer interface {
	Start(ctx context.Context)
}
