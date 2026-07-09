package main

import (
	"context"
	"log"
	"time"

	"jianghu-kaoqing/backend/internal/config"
	"jianghu-kaoqing/backend/internal/domain"
	"jianghu-kaoqing/backend/internal/httpapi"
	"jianghu-kaoqing/backend/internal/store"
)

func main() {
	cfg := config.Load()
	seed := domain.SeedState()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var st store.Store = store.NewMemoryStore(seed)
	if cfg.DatabaseURL != "" {
		pg, err := store.NewPostgresStore(ctx, cfg.DatabaseURL, seed)
		if err != nil {
			log.Printf("postgres unavailable, falling back to memory store: %v", err)
		} else {
			st = pg
			log.Print("using postgres store")
		}
	} else {
		log.Print("DATABASE_URL is empty, using memory store")
	}

	router := httpapi.NewRouter(cfg, st)
	log.Printf("attendance backend listening on %s", cfg.Addr)
	if err := router.Run(cfg.Addr); err != nil {
		log.Fatal(err)
	}
}
