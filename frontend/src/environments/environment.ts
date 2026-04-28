export interface Environment {
  production: boolean;
  apiUrl: string;
  authProvider: 'keycloak' | 'zitadel' | 'ory';
  keycloakIssuer: string;
  zitadelIssuer: string;
  oryIssuer: string;
}

export const environment = {
  production: false,
  apiUrl: 'http://localhost:8081',
  authProvider: 'ory',
  keycloakIssuer: 'http://localhost:8082/realms/acme',
  zitadelIssuer: 'http://localhost:8080',
  oryIssuer: 'http://localhost:4444'
};

