package model

import (
	"time"
)

type ChainType string

const (
	ChainBTC ChainType = "BTC"
	ChainETH ChainType = "ETH"
)

// Block represents a generic blockchain block
type Block struct {
	ID        uint64    `json:"id" db:"id"`
	Chain     ChainType `json:"chain" db:"chain"`
	Height    uint64    `json:"height" db:"height"`
	Hash      string    `json:"hash" db:"hash"`
	ParentHash string   `json:"parent_hash" db:"parent_hash"`
	Timestamp time.Time `json:"timestamp" db:"timestamp"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// Transaction represents a generic blockchain transaction
type Transaction struct {
	ID        uint64    `json:"id" db:"id"`
	Chain     ChainType `json:"chain" db:"chain"`
	Hash      string    `json:"hash" db:"hash"`
	BlockHash string    `json:"block_hash" db:"block_hash"`
	Height    uint64    `json:"height" db:"height"`
	From      string    `json:"from_address" db:"from_address"`
	To        string    `json:"to_address" db:"to_address"`
	Value     string    `json:"value" db:"value"` // Stored as string to handle large numbers (Wei/Satoshi)
	Status    string    `json:"status" db:"status"` // "success", "failed", "pending"
	Timestamp time.Time `json:"timestamp" db:"timestamp"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// IndexerState tracks the indexing progress
type IndexerState struct {
	Chain             ChainType `json:"chain" db:"chain"`
	LastIndexedHeight uint64    `json:"last_indexed_height" db:"last_indexed_height"`
	UpdatedAt         time.Time `json:"updated_at" db:"updated_at"`
}
