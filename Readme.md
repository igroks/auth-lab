<div align="center">

# 🔐 Auth Lab

**A practical playground for comparing Identity & Access Management solutions**  
Test Keycloak, Zitadel, and Ory (Hydra + Kratos) against a real Go API and Angular frontend — swap providers with a single environment variable.

[![Go](https://img.shields.io/badge/Go-1.22-00ADD8?style=flat-square&logo=go)](https://go.dev/)
[![Angular](https://img.shields.io/badge/Angular-17-DD0031?style=flat-square&logo=angular)](https://angular.io/)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?style=flat-square&logo=docker)](https://docs.docker.com/compose/)
[![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)](LICENSE)

</div>

---

## 📖 Overview

Auth Lab is a structured environment designed to **evaluate and compare authentication providers** in a realistic full-stack application. Instead of reading documentation in isolation, you can run each provider side-by-side and observe how they behave under the same conditions.

The project uses a **strategy pattern** throughout — both the Go API and the Angular frontend can switch providers via a single environment variable, without changing any business logic.

---

## 🏛️ Architecture

The project follows **Clean Architecture** and **Hexagonal Architecture (Ports & Adapters)** principles, ensuring that authentication providers are treated as interchangeable infrastructure — never leaking into the domain.

```
auth-lab/
├── api/                        # Go REST API
│   ├── cmd/api/                # Entry point
│   └── internal/
│       ├── domain/             # Business rules & entities
│       ├── application/        # Use cases (UserService, AuthService)
│       ├── ports/              # Interfaces (AuthProvider port)
│       ├── adapters/
│       │   ├── auth/           # Keycloak / Zitadel / Ory adapters
│       │   └── db/postgres/    # PostgreSQL repository
│       └── infrastructure/http/ # Chi router & HTTP handlers
│
├── frontend/                   # Angular 17 SPA
│   └── src/app/core/auth/
│       └── strategies/         # Keycloak / Zitadel / Ory strategies
│
└── infra/                      # Docker Compose per provider
    ├── keycloak/
    ├── zitadel/
    └── ory/                    # Hydra + Kratos + Self-Service UI
```

### Core Auth Port (Go)

All providers implement the same interface — the domain never knows which IAM is running:

```go
type AuthProvider interface {
    ValidateToken(ctx context.Context, token string) (*Claims, error)
}
```

### Auth Strategy Pattern (Angular)

The frontend resolves the correct OIDC configuration at startup based on `environment.authProvider`:

```typescript
// environment.ts
export const environment = {
  authProvider: 'ory', // 'keycloak' | 'zitadel' | 'ory'
  oryIssuer:      'http://localhost:4444',
  keycloakIssuer: 'http://localhost:8082/realms/acme',
  zitadelIssuer:  'http://localhost:8080',
};
```

---

## 🔐 Providers Under Test

| Provider | Type | Notes |
|---|---|---|
| **Keycloak** | All-in-one IAM | Battle-tested, feature-rich, Java-based |
| **Zitadel** | Cloud-native IAM | Modern Go-based, multi-tenancy first-class |
| **Ory Hydra + Kratos** | Headless stack | Hydra (OAuth2/OIDC) + Kratos (identity management) |

---

## 🛠️ Tech Stack

| Layer | Technology |
|---|---|
| API | Go 1.22, Chi router, `golang-jwt`, `keyfunc` |
| Frontend | Angular 17, `angular-oauth2-oidc` |
| Database | PostgreSQL 15 |
| Infrastructure | Docker Compose (one stack per provider) |
| Auth | OAuth 2.0 Authorization Code + PKCE |

---

## 🚀 Getting Started

### Prerequisites

- [Docker](https://docs.docker.com/get-docker/) & Docker Compose
- [Go 1.22+](https://go.dev/dl/) *(for running the API locally)*
- [Node.js 18+](https://nodejs.org/) *(for running the frontend locally)*

### Shared network

All stacks share a Docker network. Create it once before starting any stack:

```bash
docker network create auth_net
```

---

## 🐳 Running Each Provider

Each provider has its own isolated `docker-compose` file. Start only the stack you want to test.

### 🟡 Keycloak

```bash
docker compose -f infra/keycloak/docker-compose.yaml up -d
```

Then update `frontend/src/environments/environment.ts`:

```typescript
authProvider: 'keycloak',
```

### 🔵 Zitadel

```bash
docker compose -f infra/zitadel/docker-compose.yml up -d
```

Then update `environment.ts`:

```typescript
authProvider: 'zitadel',
```

### 🟣 Ory (Hydra + Kratos)

```bash
docker compose -f infra/ory/docker-compose.yaml up -d
```

Then update `environment.ts`:

```typescript
authProvider: 'ory',
```

---

### API

```bash
# Set the provider via environment variables
AUTH_PROVIDER=ory \
AUTH_JWKS_URL=http://localhost:4444/.well-known/jwks.json \
docker compose -f api/docker-compose.yml up -d
```

| Variable | Description | Example |
|---|---|---|
| `AUTH_PROVIDER` | Which provider to use | `keycloak`, `zitadel`, `ory` |
| `AUTH_JWKS_URL` | JWKS endpoint for token validation | `http://localhost:4444/.well-known/jwks.json` |

### Frontend

```bash
docker compose -f frontend/docker-compose.yml up -d
```

Or locally:

```bash
cd frontend && npm install && npm start
```

---

## 🌐 Service Endpoints

| Service | URL | Credentials |
|---|---|---|
| **Frontend** | http://localhost:4200 | — |
| **API** | http://localhost:8081 | — |
| **Keycloak Admin** | http://localhost:8082 | `admin` / `admin` |
| **Zitadel** | http://localhost:8080 | see `.env` |
| **Ory Self-Service UI** | http://localhost:3000 | — |
| **Hydra (public)** | http://localhost:4444 | — |
| **Hydra (admin)** | http://localhost:4445 | — |
| **Kratos (public)** | http://localhost:4433 | — |

---

## 🔄 Authentication Flow

The project uses **OAuth 2.0 Authorization Code flow with PKCE** across all providers:

```
Angular SPA (4200)
    │
    ├─ initCodeFlow() ──────────────────► Provider Auth Endpoint
    │                                          │
    │◄─────────────── redirect with code ──────┘
    │
    ├─ exchange code for tokens ────────► Provider Token Endpoint
    │◄─────────────── access_token + id_token ─┘
    │
    ├─ API request (Bearer token) ──────► Go API (8081)
    │                                          │
    │                                     validates JWT via JWKS
    │◄─────────────── protected resource ──────┘
```

---

## 🗂️ API Endpoints

| Method | Path | Auth Required | Description |
|---|---|---|---|
| `GET` | `/health` | No | Health check |
| `GET` | `/users/me` | Yes | Get current user profile |
| `GET` | `/users` | Yes | List all users |

An [API collection](api/auth-lab.collection.json) is available for import into any REST client.

---

## 📁 Project Structure Detail

```
api/internal/adapters/auth/
├── factory.go          # Resolves the correct adapter from AUTH_PROVIDER
├── keycloak/           # Keycloak JWT validation adapter
├── zitadel/            # Zitadel JWT validation adapter
└── ory/                # Ory Hydra JWT validation adapter

frontend/src/app/core/auth/
├── auth.service.ts         # Bootstraps the configured strategy
├── auth-strategy.ts        # AuthProviderStrategy interface
└── strategies/
    ├── keycloak.strategy.ts
    ├── zitadel.strategy.ts
    └── ory.strategy.ts
```

---

## 🤝 Contributing

This is a learning and evaluation project. Feel free to open issues or PRs to add new providers, fix configurations, or improve documentation.

---

<div align="center">

Made with ☕ and too many OAuth2 redirect loops.

</div>
