import { Injectable } from '@angular/core';
import { OAuthService, AuthConfig } from 'angular-oauth2-oidc';
import { KeycloakStrategy } from './strategies/keycloak.strategy';
import { ZitadelStrategy } from './strategies/zitadel.strategy';
import { OryStrategy } from './strategies/ory.strategy';
import { environment } from '../../../environments/environment';

@Injectable({ providedIn: 'root' })
export class AuthService {
  constructor(
    private oauthService: OAuthService,
    private keycloak: KeycloakStrategy,
    private zitadel: ZitadelStrategy,
    private ory: OryStrategy
  ) {}

  public initialize() {
    let authConfig: AuthConfig;

    switch (environment.authProvider) {
      case 'keycloak':
        authConfig = this.keycloak.getConfig();
        break;
      case 'zitadel':
        authConfig = this.zitadel.getConfig();
        break;
      case 'ory':
        authConfig = this.ory.getConfig();
        break;
      default:
        authConfig = this.keycloak.getConfig();
    }

    this.oauthService.configure(authConfig);
    this.oauthService.setupAutomaticSilentRefresh();
    this.oauthService.loadDiscoveryDocumentAndTryLogin();
  }

  public login() {
    this.oauthService.initCodeFlow();
  }

  public logout() {
    this.oauthService.logOut();
  }

  public get identityClaims() {
    return this.oauthService.getIdentityClaims();
  }

  public get accessToken() {
    return this.oauthService.getAccessToken();
  }

  public get isLoggedIn() {
    return this.oauthService.hasValidAccessToken();
  }
}
