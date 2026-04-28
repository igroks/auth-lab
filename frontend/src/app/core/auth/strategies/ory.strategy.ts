import { Injectable } from '@angular/core';
import { AuthConfig } from 'angular-oauth2-oidc';
import { AuthProviderStrategy } from '../auth-strategy';
import { environment } from '../../../../environments/environment';

@Injectable({ providedIn: 'root' })
export class OryStrategy extends AuthProviderStrategy {
  name = 'ory';

  getConfig(): AuthConfig {
    return {
      issuer: environment.oryIssuer,
      redirectUri: window.location.origin + '/callback',
      clientId: 'meu-servico-api',
      responseType: 'code',
      scope: 'openid profile offline_access',
      showDebugInformation: true,
      requireHttps: false,
      strictDiscoveryDocumentValidation: false
    };
  }
}
