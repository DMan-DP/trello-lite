package main

import (
	"log"
	"net/http"
	"time"
	"trello-lite/internal/config"
	"trello-lite/internal/handler"
	"trello-lite/internal/repository"
)

func main() {
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Error creating config: %v", err)
	}

	db, err := repository.OpenDB(cfg.SQLitePath)
	if err != nil {
		log.Fatalf("Error opening database: %v", err)
	}
	defer repository.CloseDB(db)

	err = repository.Migration(db, "migrations")
	if err != nil {
		_ = repository.CloseDB(db)
		log.Fatalf("Error migrating database: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handler.Health)

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("Server started on %s\n", cfg.HTTPAddr)
	if err = server.ListenAndServe(); err != nil {
		_ = repository.CloseDB(db)
		log.Fatalf("Error starting server: %v", err)
	}
}
