package main

import (
	application "indexer"
	"indexer/internal/config"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using defaults")
	}

	log.Println("Loading configuration...")
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	app := application.NewApplication(cfg)

	if err := app.StartService(); err != nil {
		log.Printf("Application exit with error: %v", err)
		os.Exit(1)
	}
}
