package auth

import (
	"fmt"

	"auth-lab/internal/adapters/auth/keycloak"
	"auth-lab/internal/adapters/auth/ory"
	"auth-lab/internal/adapters/auth/zitadel"
	"auth-lab/internal/domain"
	"auth-lab/internal/ports"
)

func InitProvider(providerType string, config map[string]string) (ports.TokenValidator, error) {
	switch domain.AuthProviderType(providerType) {
	case domain.ProviderKeycloak:
		return keycloak.NewValidator(config)
	case domain.ProviderZitadel:
		return zitadel.NewValidator(config)
	case domain.ProviderORY:
		return ory.NewValidator(config)
	default:
		return nil, fmt.Errorf("unsupported or missing provider type. Allowed values: keycloak, zitadel, ory")
	}
}
