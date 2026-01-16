package eth

import (
	"context"
	"fmt"
	"indexer/internal/config"
	"indexer/internal/indexer"
	"indexer/internal/model"
	"log"
	"time"
)

type ETHIndexer struct {
	client indexer.ETHClientI
	repo   indexer.Repository
	cfg    *config.IndexerConfig
}

func NewETHIndexer(
	client indexer.ETHClientI,
	repo indexer.Repository,
	cfg *config.IndexerConfig,
) *ETHIndexer {
	return &ETHIndexer{
		client: client,
		repo:   repo,
		cfg:    cfg,
	}
}

func (i *ETHIndexer) Start(ctx context.Context) {
	log.Println("Starting ETH Indexer...")
	ticker := time.NewTicker(10 * time.Second) // Poll every 10s
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("Stopping ETH Indexer...")
			return
		case <-ticker.C:
			if err := i.process(ctx); err != nil {
				log.Printf("Error processing ETH blocks: %v", err)
			}
		}
	}
}

func (i *ETHIndexer) process(ctx context.Context) error {
	// 1. Get current chain height
	chainHeight, err := i.client.GetBlockNumber(ctx)
	if err != nil {
		return fmt.Errorf("failed to get block number: %w", err)
	}

	// 2. Get last indexed height
	lastIndexed, err := i.repo.GetLastIndexedHeight(ctx, model.ChainETH)
	if err != nil {
		return fmt.Errorf("failed to get last indexed height: %w", err)
	}

	if lastIndexed == 0 && i.cfg.ETHStartHeight > 0 {
		lastIndexed = i.cfg.ETHStartHeight - 1
	}

	log.Printf("ETH: Chain Height: %d, Last Indexed: %d", chainHeight, lastIndexed)

	// 3. Iterate
	nextHeight := lastIndexed + 1
	endHeight := nextHeight + uint64(i.cfg.BatchSize) - 1
	if endHeight > chainHeight {
		endHeight = chainHeight
	}

	if nextHeight > chainHeight {
		return nil
	}

	for h := nextHeight; h <= endHeight; h++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		if err := i.indexBlock(ctx, h); err != nil {
			return fmt.Errorf("failed to index block %d: %w", h, err)
		}

		if err := i.repo.UpdateLastIndexedHeight(ctx, model.ChainETH, h); err != nil {
			return fmt.Errorf("failed to update state %d: %w", h, err)
		}
	}

	return nil
}

func (i *ETHIndexer) indexBlock(ctx context.Context, height uint64) error {
	block, txs, err := i.client.GetBlockByNumber(ctx, height)
	if err != nil {
		return fmt.Errorf("failed to get block %d: %w", height, err)
	}

	log.Printf("ETH: Indexing block %d (%s) with %d txs", height, block.Hash, len(txs))

	if err := i.repo.SaveBlockAndTransactions(ctx, block, txs); err != nil {
		return fmt.Errorf("failed to save block data: %w", err)
	}

	return nil
}
