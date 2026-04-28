import { Injectable } from '@angular/core';
import { AuthConfig } from 'angular-oauth2-oidc';
import { AuthProviderStrategy } from '../auth-strategy';
import { environment } from '../../../../environments/environment';

@Injectable({ providedIn: 'root' })
export class ZitadelStrategy extends AuthProviderStrategy {
  name = 'zitadel';

  getConfig(): AuthConfig {
    return {
      issuer: environment.zitadelIssuer,
      redirectUri: window.location.origin + '/callback',
      clientId: '370522567666106373',
      responseType: 'code',
      scope: 'openid profile email',
      showDebugInformation: true,
      requireHttps: false,
      strictDiscoveryDocumentValidation: false
    };
  }
}
