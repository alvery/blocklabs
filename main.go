package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"awesomeProject1/handler"
	"awesomeProject1/storage"
	"awesomeProject1/usecase"
)

func main() {
	store := storage.NewInMemoryPlayers()
	audit := storage.NewInMemoryAuditLog()
	svc := usecase.NewChipService(store, audit)

	if err := svc.Init(map[string]int{
		"player-123": storage.InitialChips,
		"player-456": storage.InitialChips,
	}); err != nil {
		log.Fatalf("cache warmup failed: %v", err)
	}
	log.Println("cache warmed up")

	mux := http.NewServeMux()
	handler.Register(mux, svc)

	srv := &http.Server{
		Addr:         ":8082",
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Println("server listening on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("forced shutdown: %v", err)
	}
	log.Println("server stopped")
}
