package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"trello-lite/internal/auth"
	"trello-lite/internal/config"
	"trello-lite/internal/handler"
	"trello-lite/internal/repository"
	"trello-lite/internal/service"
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

	userRepo := repository.NewUserRepo(db)
	jwtService := auth.NewJWTService(cfg.JWTSecret)
	authService := service.NewAuthService(userRepo, jwtService)
	authHandler := handler.NewAuthHandler(authService)

	boardRepo := repository.NewBoardRepo(db)
	listRepo := repository.NewListRepo(db)
	cardRepo := repository.NewCardRepo(db)

	boardService := service.NewBoardService(boardRepo, listRepo, cardRepo)
	listService := service.NewListService(listRepo)
	cardService := service.NewCardService(cardRepo, listRepo)

	boardHandler := handler.NewBoardHandler(boardService)
	listHandler := handler.NewListHandler(listService)
	cardHandler := handler.NewCardHandler(cardService)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handler.Health)

	mux.HandleFunc("POST /auth/register", authHandler.Register)
	mux.HandleFunc("POST /auth/login", authHandler.Login)
	mux.Handle("GET /auth/me", jwtService.Middleware(http.HandlerFunc(authHandler.Me)))

	mux.Handle("POST /boards", jwtService.Middleware(http.HandlerFunc(boardHandler.CreateBoard)))
	mux.Handle("GET /boards", jwtService.Middleware(http.HandlerFunc(boardHandler.GetBoards)))
	mux.Handle("GET /boards/{id}", jwtService.Middleware(http.HandlerFunc(boardHandler.GetBoard)))
	mux.Handle("PUT /boards/{id}", jwtService.Middleware(http.HandlerFunc(boardHandler.UpdateBoard)))
	mux.Handle("DELETE /boards/{id}", jwtService.Middleware(http.HandlerFunc(boardHandler.DeleteBoard)))

	mux.Handle("POST /boards/{id}/lists", jwtService.Middleware(http.HandlerFunc(listHandler.CreateList)))
	mux.Handle("GET /boards/{id}/lists", jwtService.Middleware(http.HandlerFunc(listHandler.GetLists)))
	mux.Handle("GET /lists/{id}", jwtService.Middleware(http.HandlerFunc(listHandler.GetList)))
	mux.Handle("PUT /lists/{id}", jwtService.Middleware(http.HandlerFunc(listHandler.UpdateList)))
	mux.Handle("PATCH /lists/{id}/move", jwtService.Middleware(http.HandlerFunc(listHandler.MoveList)))
	mux.Handle("DELETE /lists/{id}", jwtService.Middleware(http.HandlerFunc(listHandler.DeleteList)))

	mux.Handle("POST /lists/{id}/cards", jwtService.Middleware(http.HandlerFunc(cardHandler.CreateCard)))
	mux.Handle("GET /lists/{id}/cards", jwtService.Middleware(http.HandlerFunc(cardHandler.GetCards)))
	mux.Handle("GET /cards/{id}", jwtService.Middleware(http.HandlerFunc(cardHandler.GetCard)))
	mux.Handle("PUT /cards/{id}", jwtService.Middleware(http.HandlerFunc(cardHandler.UpdateCard)))
	mux.Handle("PATCH /cards/{id}/move", jwtService.Middleware(http.HandlerFunc(cardHandler.MoveCard)))
	mux.Handle("DELETE /cards/{id}", jwtService.Middleware(http.HandlerFunc(cardHandler.DeleteCard)))

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler.WithTimeout(mux, 5*time.Second),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("Server started on %s\n", cfg.HTTPAddr)
	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("listen: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	log.Println("Shutting down server")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
