import { AuthConfig } from 'angular-oauth2-oidc';

export abstract class AuthProviderStrategy {
  abstract name: string;
  abstract getConfig(): AuthConfig;
}
