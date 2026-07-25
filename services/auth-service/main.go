package main

import (
	"log"
	"net/http"

	chi "github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"

	"auth-service/internal/config"
	"auth-service/internal/db"
	"auth-service/internal/events"
	"auth-service/internal/handlers"
)

func main() {
	godotenv.Load(".env.local") // Load environment variables from .env.local file
	cfg := config.Load()

	database := db.Connect(cfg.DatabaseURL)
	publisher := events.NewPublisher(cfg.SQSQueueURL, cfg.AWSRegion)
	webhookHandler := handlers.NewWebhookHandler(database, publisher, cfg.PrivyWebhookSecret)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", handlers.Health)
	r.Post("/webhooks/privy", webhookHandler.Handle)

	log.Printf("auth-service listening on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
