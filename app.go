package application

import (
	"context"
	"fmt"
	"indexer/internal/config"
	"indexer/internal/indexer"
	"indexer/internal/indexer/btc"
	"indexer/internal/indexer/eth"
	btcinfra "indexer/internal/infrastructure/btc"
	"indexer/internal/infrastructure/db"
	ethinfra "indexer/internal/infrastructure/eth"
	"indexer/internal/infrastructure/redis"
	"indexer/internal/repository"
	"indexer/internal/server"
	"indexer/internal/server/handlers"
	"indexer/internal/service"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type Application struct {
	Cfg *config.Config
}

func NewApplication(cfg *config.Config) *Application {
	return &Application{Cfg: cfg}
}

func (app *Application) StartService() error {
	log.Println("Starting application...")

	// 1. Setup DB
	database, err := db.NewPostgresDB(app.Cfg.DB)
	if err != nil {
		return fmt.Errorf("failed to init db: %w", err)
	}
	defer database.Close()

	// 2. Setup Redis (Initialized but not strictly used in indexer logic yet as per prompt reqs, but wired)
	rdb, err := redis.NewRedisClient(app.Cfg.Redis)
	if err != nil {
		// Log error but maybe don't fail hard if not critical?
		// For this task, let's look at requirements.
		// "setup redis" is required.
		log.Printf("Warning: Failed to init redis: %v", err)
		// return fmt.Errorf("failed to init redis: %w", err)
	} else {
		defer rdb.Close()
	}

	// 3. Setup Infrastructure Clients
	btcClient := btcinfra.NewBTCClient(app.Cfg.BTC)
	ethClient := ethinfra.NewETHClient(app.Cfg.ETH)

	// 4. Setup Indexer Services (DI)
	btcIdx := btc.NewBTCIndexer(btcClient, database, app.Cfg.Indexer)
	ethIdx := eth.NewETHIndexer(ethClient, database, app.Cfg.Indexer)

	// 5. Setup Orchestrator
	orch := indexer.NewOrchestrator(btcIdx, ethIdx)

	// 6. Setup API Layers
	// Need gorm DB connection. Implementation logic:
	// The db.PostgresDB struct holds *sql.DB.
	// We need to upgrade this to GORM or just use sql.DB if we weren't forced to use GORM.
	// Requirement said "Use GORM".
	// We can initialize GORM using the existing sql DB connection or creating a new one.
	// For cleaner separation let's open a GORM connection using the config.

	// Re-using config to open GORM connection
	gormDB, err := db.NewGormDB(app.Cfg.DB)
	if err != nil {
		return fmt.Errorf("failed to init gorm db: %w", err)
	}

	// Repositories
	blockRepo := repository.NewBlockRepository(gormDB)
	txRepo := repository.NewTransactionRepository(gormDB)

	// Services
	blockSvc := service.NewBlockService(blockRepo)
	txSvc := service.NewTransactionService(txRepo)

	// Handlers
	blockH := handlers.NewBlockHandler(blockSvc)
	txH := handlers.NewTransactionHandler(txSvc)

	// Router
	router := server.SetupRouter(blockH, txH)

	// 7. Graceful Shutdown & Start
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle OS signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigChan
		log.Printf("Received signal: %v. Shutting down...", sig)
		cancel()
	}()

	// Start Indexers
	log.Println("Starting indexers...")
	go orch.Start(ctx)

	// Start HTTP Server
	srv := &http.Server{
		Addr:    ":8081",
		Handler: router,
	}

	go func() {
		log.Println("Starting HTTP server on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	// Wait for signal
	<-sigChan
	log.Println("Shutting down...")
	cancel()

	// Shutdown HTTP Server
	ctxShut, cancelShut := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShut()
	if err := srv.Shutdown(ctxShut); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	return nil
}
