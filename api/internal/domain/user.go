package domain

import (
	"time"

	"github.com/google/uuid"
)

type AuthProviderType string

const (
	ProviderKeycloak AuthProviderType = "keycloak"
	ProviderZitadel  AuthProviderType = "zitadel"
	ProviderORY      AuthProviderType = "ory"
)

type User struct {
	ID           uuid.UUID `json:"id"`
	ExternalID   string    `json:"external_id"`
	ProviderType string    `json:"provider_type"`
	Email        string    `json:"email"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
