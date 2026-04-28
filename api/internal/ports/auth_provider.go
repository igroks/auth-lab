package ports

import (
	"context"

	"auth-lab/internal/domain"
)

type TokenClaims struct {
	ExternalID string
	Email      string
}

type TokenValidator interface {
	ValidateToken(ctx context.Context, token string) (*TokenClaims, error)
	GetProviderType() domain.AuthProviderType
}
