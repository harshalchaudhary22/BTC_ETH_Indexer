package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	DB      *DBConfig
	BTC     *BTCConfig
	ETH     *ETHConfig
	Indexer *IndexerConfig
	Redis   *RedisConfig
}

type DBConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type BTCConfig struct {
	RPCURL  string
	RPCUser string
	RPCPass string
}

type ETHConfig struct {
	RPCURL string
}

type IndexerConfig struct {
	BTCStartHeight uint64
	ETHStartHeight uint64
	BatchSize      int
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

func LoadConfig() (*Config, error) {
	dbCfg, err := LoadDBConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load DB config: %w", err)
	}

	btcCfg, err := LoadBTCConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load BTC config: %w", err)
	}

	ethCfg, err := LoadETHConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load ETH config: %w", err)
	}

	indexerCfg, err := LoadIndexerConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load indexer config: %w", err)
	}

	redisCfg, err := LoadRedisConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load Redis config: %w", err)
	}

	return &Config{
		DB:      dbCfg,
		BTC:     btcCfg,
		ETH:     ethCfg,
		Indexer: indexerCfg,
		Redis:   redisCfg,
	}, nil
}

func LoadDBConfig() (*DBConfig, error) {
	portStr := getEnv("DB_PORT", "5436")
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return nil, fmt.Errorf("invalid DB_PORT: %w", err)
	}

	return &DBConfig{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     port,
		User:     getEnv("DB_USER", "postgres"),
		Password: getEnv("DB_PASSWORD", "postgres"),
		DBName:   getEnv("DB_NAME", "indexer"),
		SSLMode:  getEnv("DB_SSLMODE", "disable"),
	}, nil
}

func LoadBTCConfig() (*BTCConfig, error) {
	return &BTCConfig{
		RPCURL:  getEnv("BTC_RPC_URL", "http://localhost:8332"),
		RPCUser: getEnv("BTC_RPC_USER", "user"),
		RPCPass: getEnv("BTC_RPC_PASS", "pass"),
	}, nil
}

func LoadETHConfig() (*ETHConfig, error) {
	return &ETHConfig{
		RPCURL: getEnv("ETH_RPC_URL", "http://localhost:8545"),
	}, nil
}

func LoadIndexerConfig() (*IndexerConfig, error) {
	btcStart := getEnv("BTC_START_HEIGHT", "0")
	ethStart := getEnv("ETH_START_HEIGHT", "0")
	batchSize := getEnv("INDEXER_BATCH_SIZE", "10")

	btcH, err := strconv.ParseUint(btcStart, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid BTC_START_HEIGHT: %w", err)
	}
	ethH, err := strconv.ParseUint(ethStart, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid ETH_START_HEIGHT: %w", err)
	}
	batch, err := strconv.Atoi(batchSize)
	if err != nil {
		return nil, fmt.Errorf("invalid INDEXER_BATCH_SIZE: %w", err)
	}

	return &IndexerConfig{
		BTCStartHeight: btcH,
		ETHStartHeight: ethH,
		BatchSize:      batch,
	}, nil
}

func LoadRedisConfig() (*RedisConfig, error) {
	dbStr := getEnv("REDIS_DB", "0")
	db, err := strconv.Atoi(dbStr)
	if err != nil {
		return nil, fmt.Errorf("invalid REDIS_DB: %w", err)
	}

	return &RedisConfig{
		Addr:     getEnv("REDIS_ADDR", "localhost:6379"),
		Password: getEnv("REDIS_PASSWORD", ""),
		DB:       db,
	}, nil
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
