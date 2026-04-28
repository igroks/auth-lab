import { Injectable } from '@angular/core';
import { AuthConfig } from 'angular-oauth2-oidc';
import { AuthProviderStrategy } from '../auth-strategy';
import { environment } from '../../../../environments/environment';

@Injectable({ providedIn: 'root' })
export class KeycloakStrategy extends AuthProviderStrategy {
  name = 'keycloak';

  getConfig(): AuthConfig {
    return {
      issuer: environment.keycloakIssuer,
      redirectUri: window.location.origin + '/callback',
      clientId: 'frontend-client',
      responseType: 'code',
      scope: 'openid profile email',
      showDebugInformation: true,
      requireHttps: false,
      strictDiscoveryDocumentValidation: false
    };
  }
}
