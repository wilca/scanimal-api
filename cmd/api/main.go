package main

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/scanimal/api/internal/infrastructure/config"
	"github.com/scanimal/api/internal/infrastructure/http"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	cfg := config.Load()

	db, err := config.NewMySQL(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	router := http.NewRouter(db, cfg)

	log.Printf("Starting Scanimal API on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
