package application

import (
	"context"

	"auth-lab/internal/ports"
)

type AuthService interface {
	ValidateToken(ctx context.Context, tokenStr string) (*ports.TokenClaims, error)
}

type authService struct {
	validator ports.TokenValidator
}

func NewAuthService(validator ports.TokenValidator) AuthService {
	return &authService{validator: validator}
}

func (s *authService) ValidateToken(ctx context.Context, tokenStr string) (*ports.TokenClaims, error) {
	return s.validator.ValidateToken(ctx, tokenStr)
}
