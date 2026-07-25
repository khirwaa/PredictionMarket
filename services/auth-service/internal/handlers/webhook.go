package handlers

import (
	"database/sql"
	"encoding/json"
	"io"
	"log"
	"net/http"

	"auth-service/internal/db"
	"auth-service/internal/events"
	"auth-service/internal/privy"
)

type WebhookHandler struct {
	database      *sql.DB
	publisher     *events.Publisher
	webhookSecret string
}

func NewWebhookHandler(database *sql.DB, publisher *events.Publisher, secret string) *WebhookHandler {
	return &WebhookHandler{
		database:      database,
		publisher:     publisher,
		webhookSecret: secret,
	}
}

// PrivyWebhookPayload is the shape Privy sends for all webhook events.
type PrivyWebhookPayload struct {
	Event string `json:"event"`
	User  struct {
		ID    string `json:"id"`
		Email *struct {
			Address string `json:"address"`
		} `json:"email"`
		LinkedAccounts []struct {
			Type    string `json:"type"`
			Address string `json:"address"`
		} `json:"linkedAccounts"`
	} `json:"user"`
}

func (h *WebhookHandler) Handle(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "cannot read body", http.StatusBadRequest)
		return
	}

	// Reject anything not signed by Privy
	sig := r.Header.Get("privy-signature")
	if !privy.VerifyWebhookSignature(body, sig, h.webhookSecret) {
		http.Error(w, "invalid signature", http.StatusUnauthorized)
		return
	}

	var payload PrivyWebhookPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	switch payload.Event {
	case "user.created":
		h.handleUserCreated(payload)
	default:
		// Acknowledge but ignore events we don't subscribe to
	}

	w.WriteHeader(http.StatusOK)
}

func (h *WebhookHandler) handleUserCreated(payload PrivyWebhookPayload) {
	email := ""
	if payload.User.Email != nil {
		email = payload.User.Email.Address
	}

	walletAddress := ""
	for _, acct := range payload.User.LinkedAccounts {
		if acct.Type == "wallet" {
			walletAddress = acct.Address
			break
		}
	}

	created, err := db.CreateUserIfNotExists(h.database, payload.User.ID, email, walletAddress)
	if err != nil {
		log.Printf("ERROR creating user %s: %v", payload.User.ID, err)
		return
	}

	// Only publish if this is genuinely a new user.
	// Privy can deliver the same webhook more than once — ON CONFLICT DO NOTHING
	// in the DB query tells us whether this was a duplicate.
	if created {
		if err := h.publisher.PublishUserCreated(payload.User.ID); err != nil {
			log.Printf("ERROR publishing user.created for %s: %v", payload.User.ID, err)
		}
	}
}
