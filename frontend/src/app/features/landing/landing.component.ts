import { Component, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { AuthService } from '../../core/auth/auth.service';
import { environment } from '../../../environments/environment';

@Component({
  selector: 'app-landing',
  standalone: true,
  imports: [CommonModule],
  template: `
    <div class="landing-container">
      <h1>Welcome to Auth Lab</h1>
      <p>Secure Angular Identity built upon Keycloak, Zitadel & ORY seamlessly!</p>
      <div class="actions">
        <button (click)="login()">Login with configured Identity Provider</button>
      </div>
      <p style="margin-top:20px; font-size: 0.8em; color: gray;">Currently using: {{ currentProvider }}</p>
    </div>
  `,
  styles: [`
    .landing-container { display: flex; flex-direction: column; align-items: center; justify-content: center; height: 100vh; font-family: sans-serif; }
    h1 { color: #333; font-size: 3rem; margin-bottom: 0.5rem; }
    p { color: #666; font-size: 1.2rem; }
    button { margin-top: 2rem; padding: 10px 20px; font-size: 1.2rem; cursor: pointer; background: #007bff; color: #fff; border: none; border-radius: 4px; }
    button:hover { background: #0056b3; }
  `]
})
export class LandingComponent {
  private authService = inject(AuthService);
  public currentProvider = environment.authProvider;

  login() {
    this.authService.login();
  }
}
