package db

import (
	"context"
	"database/sql"
	"fmt"
	"indexer/internal/config"
	"indexer/internal/model"
	"time"

	_ "github.com/lib/pq"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type PostgresDB struct {
	db *sql.DB
}

func NewGormDB(cfg *config.DBConfig) (*gorm.DB, error) {
	connStr := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s",
		cfg.Host, cfg.User, cfg.Password, cfg.DBName, cfg.Port, cfg.SSLMode)

	return gorm.Open(postgres.Open(connStr), &gorm.Config{})
}

func NewPostgresDB(cfg *config.DBConfig) (*PostgresDB, error) {
	connStr := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Create tables if not exist (simple migration for this task)
	if err := createTables(db); err != nil {
		return nil, fmt.Errorf("failed to create tables: %w", err)
	}

	return &PostgresDB{db: db}, nil
}

func (p *PostgresDB) Close() error {
	return p.db.Close()
}

func createTables(db *sql.DB) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS blocks (
			id SERIAL PRIMARY KEY,
			chain VARCHAR(10) NOT NULL,
			height BIGINT NOT NULL,
			hash VARCHAR(255) NOT NULL,
			parent_hash VARCHAR(255) NOT NULL,
			timestamp TIMESTAMP NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(chain, height),
			UNIQUE(chain, hash)
		);`,
		`CREATE TABLE IF NOT EXISTS transactions (
			id SERIAL PRIMARY KEY,
			chain VARCHAR(10) NOT NULL,
			hash VARCHAR(255) NOT NULL,
			block_hash VARCHAR(255) NOT NULL,
			height BIGINT NOT NULL,
			from_address VARCHAR(255),
			to_address VARCHAR(255),
			value VARCHAR(255),
			status VARCHAR(50),
			timestamp TIMESTAMP NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(chain, hash)
		);`,
		`CREATE TABLE IF NOT EXISTS indexer_state (
			chain VARCHAR(10) PRIMARY KEY,
			last_indexed_height BIGINT NOT NULL,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);`,
	}

	for _, q := range queries {
		if _, err := db.Exec(q); err != nil {
			return err
		}
	}
	return nil
}

// Repository Implementation

func (p *PostgresDB) SaveBlock(ctx context.Context, block *model.Block) error {
	query := `
		INSERT INTO blocks (chain, height, hash, parent_hash, timestamp, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (chain, height) DO UPDATE SET 
			hash = EXCLUDED.hash,
			parent_hash = EXCLUDED.parent_hash,
			timestamp = EXCLUDED.timestamp
	`
	_, err := p.db.ExecContext(ctx, query, block.Chain, block.Height, block.Hash, block.ParentHash, block.Timestamp, time.Now())
	return err
}

func (p *PostgresDB) SaveTransaction(ctx context.Context, tx *model.Transaction) error {
	query := `
		INSERT INTO transactions (chain, hash, block_hash, height, from_address, to_address, value, status, timestamp, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (chain, hash) DO NOTHING
	`
	_, err := p.db.ExecContext(ctx, query, tx.Chain, tx.Hash, tx.BlockHash, tx.Height, tx.From, tx.To, tx.Value, tx.Status, tx.Timestamp, time.Now())
	return err
}

func (p *PostgresDB) GetLastIndexedHeight(ctx context.Context, chain model.ChainType) (uint64, error) {
	query := `SELECT last_indexed_height FROM indexer_state WHERE chain = $1`
	var height uint64
	err := p.db.QueryRowContext(ctx, query, chain).Scan(&height)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return height, err
}

func (p *PostgresDB) UpdateLastIndexedHeight(ctx context.Context, chain model.ChainType, height uint64) error {
	query := `
		INSERT INTO indexer_state (chain, last_indexed_height, updated_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (chain) DO UPDATE SET 
			last_indexed_height = EXCLUDED.last_indexed_height,
			updated_at = EXCLUDED.updated_at
	`
	_, err := p.db.ExecContext(ctx, query, chain, height, time.Now())
	return err
}

func (p *PostgresDB) SaveBlockAndTransactions(ctx context.Context, block *model.Block, txs []*model.Transaction) error {
	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Save Block
	blockQuery := `
		INSERT INTO blocks (chain, height, hash, parent_hash, timestamp, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (chain, height) DO UPDATE SET 
			hash = EXCLUDED.hash,
			parent_hash = EXCLUDED.parent_hash,
			timestamp = EXCLUDED.timestamp
	`
	if _, err := tx.ExecContext(ctx, blockQuery, block.Chain, block.Height, block.Hash, block.ParentHash, block.Timestamp, time.Now()); err != nil {
		return fmt.Errorf("failed to save block: %w", err)
	}

	// Save Transactions
	txQuery := `
		INSERT INTO transactions (chain, hash, block_hash, height, from_address, to_address, value, status, timestamp, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (chain, hash) DO NOTHING
	`
	stmt, err := tx.PrepareContext(ctx, txQuery)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, t := range txs {
		if _, err := stmt.ExecContext(ctx, t.Chain, t.Hash, t.BlockHash, t.Height, t.From, t.To, t.Value, t.Status, t.Timestamp, time.Now()); err != nil {
			return fmt.Errorf("failed to save tx %s: %w", t.Hash, err)
		}
	}

	return tx.Commit()
}
