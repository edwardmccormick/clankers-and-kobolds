package main

import (
	"context"
	"log"

	"github.com/joho/godotenv"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/api"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/config"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/db"
)

func main() {
	_ = godotenv.Load("../../.env")
	cfg := config.Load()

	ctx := context.Background()
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	r := api.SetupRouter(pool, cfg)

	log.Printf("Referee Loop API starting on :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
