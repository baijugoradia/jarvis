package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"

	"jarvis/internal/config"
	"jarvis/internal/db"
	httpserver "jarvis/internal/http"
	"jarvis/internal/integrations"
	"jarvis/internal/services/agile"
	"jarvis/internal/services/ollama"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	database, err := db.Connect(ctx, cfg.MySQLDSN)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	httpClient := &http.Client{Timeout: cfg.HTTPClientTimeout}
	ollamaClient := ollama.NewClient(cfg.OllamaURL, cfg.OllamaModel, httpClient)
	agileService := agile.NewService(database, ollamaClient, cfg.EncryptionKey, cfg.AuditLogTable)
	dispatcher := integrations.NewDispatcher(database)

	server := httpserver.NewServer(agileService, dispatcher)
	app := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: server.Router(),
	}

	go func() {
		<-ctx.Done()
		_ = app.Shutdown(context.Background())
	}()

	log.Printf("jarvis backend running on :%s", cfg.ServerPort)
	if err := app.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server stopped with error: %v", err)
	}
}
