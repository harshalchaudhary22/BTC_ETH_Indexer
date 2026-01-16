package btc

import (
	"context"
	"fmt"
	"indexer/internal/config"
	"indexer/internal/indexer"
	"indexer/internal/model"
	"log"
	"time"
)

type BTCIndexer struct {
	client indexer.BTCClientI
	repo   indexer.Repository
	cfg    *config.IndexerConfig
}

func NewBTCIndexer(
	client indexer.BTCClientI,
	repo indexer.Repository,
	cfg *config.IndexerConfig,
) *BTCIndexer {
	return &BTCIndexer{
		client: client,
		repo:   repo,
		cfg:    cfg,
	}
}

func (i *BTCIndexer) Start(ctx context.Context) {
	log.Println("Starting BTC Indexer...")
	ticker := time.NewTicker(10 * time.Second) // Poll every 10s
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("Stopping BTC Indexer...")
			return
		case <-ticker.C:
			if err := i.process(ctx); err != nil {
				log.Printf("Error processing BTC blocks: %v", err)
			}
		}
	}
}

func (i *BTCIndexer) process(ctx context.Context) error {
	// 1. Get current chain height from Node
	chainHeight, err := i.client.GetBlockCount(ctx)
	if err != nil {
		return fmt.Errorf("failed to get block count: %w", err)
	}

	// 2. Get last indexed height from DB
	lastIndexed, err := i.repo.GetLastIndexedHeight(ctx, model.ChainBTC)
	if err != nil {
		return fmt.Errorf("failed to get last indexed height: %w", err)
	}

	// If freshly started, use config start height if db is 0 (and config > 0 to differentiate from genesis)
	if lastIndexed == 0 && i.cfg.BTCStartHeight > 0 {
		lastIndexed = i.cfg.BTCStartHeight - 1
	}

	log.Printf("BTC: Chain Height: %d, Last Indexed: %d", chainHeight, lastIndexed)

	// 3. Iterate and index
	nextHeight := lastIndexed + 1
	// Limit batch size
	endHeight := nextHeight + uint64(i.cfg.BatchSize) - 1
	if endHeight > chainHeight {
		endHeight = chainHeight
	}

	if nextHeight > chainHeight {
		return nil // Synced
	}

	for h := nextHeight; h <= endHeight; h++ {
		// Check context
		if ctx.Err() != nil {
			return ctx.Err()
		}

		if err := i.indexBlock(ctx, h); err != nil {
			return fmt.Errorf("failed to index block %d: %w", h, err)
		}

		// Update state after each block to be safe
		if err := i.repo.UpdateLastIndexedHeight(ctx, model.ChainBTC, h); err != nil {
			return fmt.Errorf("failed to update state %d: %w", h, err)
		}
	}

	return nil
}

func (i *BTCIndexer) indexBlock(ctx context.Context, height uint64) error {
	hash, err := i.client.GetBlockHash(ctx, height)
	if err != nil {
		return fmt.Errorf("failed to get block hash for %d: %w", height, err)
	}

	block, txs, err := i.client.GetBlock(ctx, hash)
	if err != nil {
		return fmt.Errorf("failed to get block %s: %w", hash, err)
	}

	// Double check height matches (reorg safety check could go here)
	if block.Height != height {
		return fmt.Errorf("block height mismatch: expected %d, got %d", height, block.Height)
	}

	log.Printf("BTC: Indexing block %d (%s) with %d txs", height, hash, len(txs))

	if err := i.repo.SaveBlockAndTransactions(ctx, block, txs); err != nil {
		return fmt.Errorf("failed to save block data: %w", err)
	}

	return nil
}
