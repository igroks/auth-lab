package ory

import (
	"context"
	"fmt"

	"github.com/MicahParks/keyfunc/v2"
	"github.com/golang-jwt/jwt/v5"

	"auth-lab/internal/domain"
	"auth-lab/internal/ports"
)

type validator struct {
	jwks *keyfunc.JWKS
}

func NewValidator(config map[string]string) (ports.TokenValidator, error) {
	jwksURL, ok := config["jwks_url"]
	if !ok {
		return nil, fmt.Errorf("missing jwks_url in ory config")
	}

	jwks, err := keyfunc.Get(jwksURL, keyfunc.Options{})
	if err != nil {
		return nil, fmt.Errorf("failed to get jwks from %s: %w", jwksURL, err)
	}

	return &validator{jwks: jwks}, nil
}

func (v *validator) ValidateToken(ctx context.Context, tokenStr string) (*ports.TokenClaims, error) {
	token, err := jwt.Parse(tokenStr, v.jwks.Keyfunc)
	if err != nil {
		return nil, fmt.Errorf("failed to verify token: %w", err)
	}

	if !token.Valid {
		return nil, fmt.Errorf("token is invalid")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("invalid claims type")
	}

	externalID, _ := claims["sub"].(string)

	email, _ := claims["email"].(string)

	if traits, ok := claims["traits"].(map[string]interface{}); ok {
		if em, ok := traits["email"].(string); ok && email == "" {
			email = em
		}
	}

	return &ports.TokenClaims{
		ExternalID: externalID,
		Email:      email,
	}, nil
}

func (v *validator) GetProviderType() domain.AuthProviderType {
	return domain.ProviderORY
}
