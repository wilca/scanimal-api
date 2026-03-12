package firebase

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
	"github.com/scanimal/api/internal/infrastructure/config"
	"google.golang.org/api/option"
)

type Client struct {
	Auth *auth.Client
}

// NewClient initialises a Firebase Admin client from env-based service account credentials.
// Returns nil, nil when credentials are not configured (Google OAuth will be disabled).
func NewClient(cfg *config.Config) (*Client, error) {
	if cfg.FirebaseProjectID == "" || cfg.FirebaseClientEmail == "" || cfg.FirebasePrivateKey == "" {
		return nil, nil
	}

	// The private key stored in .env has literal \n — replace with real newlines.
	privateKey := strings.ReplaceAll(cfg.FirebasePrivateKey, `\n`, "\n")

	creds := map[string]string{
		"type":         "service_account",
		"project_id":   cfg.FirebaseProjectID,
		"private_key":  privateKey,
		"client_email": cfg.FirebaseClientEmail,
		"token_uri":    "https://oauth2.googleapis.com/token",
	}

	credJSON, err := json.Marshal(creds)
	if err != nil {
		return nil, fmt.Errorf("firebase: marshal creds: %w", err)
	}

	app, err := firebase.NewApp(context.Background(), nil, option.WithCredentialsJSON(credJSON))
	if err != nil {
		return nil, fmt.Errorf("firebase: init app: %w", err)
	}

	authClient, err := app.Auth(context.Background())
	if err != nil {
		return nil, fmt.Errorf("firebase: get auth client: %w", err)
	}

	return &Client{Auth: authClient}, nil
}
