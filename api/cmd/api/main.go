package main

import (
	"log"
	"net/http"
	"os"

	"auth-lab/internal/adapters/auth"
	"auth-lab/internal/adapters/db/postgres"
	"auth-lab/internal/application"
	appHttp "auth-lab/internal/infrastructure/http"
)

func main() {
	log.Println("Starting auth-lab API server...")

	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPass := getEnv("DB_PASS", "postgres")
	dbName := getEnv("DB_NAME", "auth_lab")

	authProviderType := getEnv("AUTH_PROVIDER", "")
	authJwksUrl := getEnv("AUTH_JWKS_URL", "")

	if authProviderType == "" || authJwksUrl == "" {
		log.Fatalf("FAIL-FAST: AUTH_PROVIDER and AUTH_JWKS_URL environment variables must be defined")
	}

	db, err := postgres.NewDB(dbHost, dbPort, dbUser, dbPass, dbName)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	log.Println("Connected to Database")

	userRepo := postgres.NewUserRepository(db)

	providerConfig := map[string]string{
		"jwks_url": authJwksUrl,
	}

	tokenValidator, err := auth.InitProvider(authProviderType, providerConfig)
	if err != nil {
		log.Fatalf("FAIL-FAST: Failed to initialize Auth Provider %s: %v", authProviderType, err)
	}
	log.Printf("Successfully initialized Auth Provider: %s", authProviderType)

	userService := application.NewUserService(userRepo)
	authService := application.NewAuthService(tokenValidator)

	router := appHttp.NewRouter(userService, authService, authProviderType)

	port := getEnv("PORT", "8080")
	log.Printf("Server listening on port %s", port)

	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
