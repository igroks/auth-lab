import { Component, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { AuthService } from '../../core/auth/auth.service';
import { environment } from '../../../environments/environment';

@Component({
  selector: 'app-dashboard',
  standalone: true,
  imports: [CommonModule],
  template: `
    <div style="padding: 2rem; font-family: sans-serif;">
      <h2>Dashboard</h2>
      <p>Welcome, {{ username }}!</p>
      
      <div style="margin-top: 1rem; border: 1px solid #ccc; padding: 1rem; border-radius: 4px;">
        <h3>Your Protected API Data:</h3>
        <pre style="background: #f4f4f4; padding: 10px; border-radius: 4px;">{{ apiData | json }}</pre>
        <button (click)="fetchApiData()" style="margin-top: 10px; padding: 5px 10px;">Refresh API Profile</button>
      </div>

      <div style="margin-top: 2rem;">
        <button (click)="logout()" style="padding: 10px 20px; cursor: pointer; background: #dc3545; color: white; border: none; border-radius: 4px;">Logout safely</button>
      </div>
    </div>
  `
})
export class DashboardComponent {
  private authService = inject(AuthService);
  private http = inject(HttpClient);
  
  public apiData: any = null;

  get username(): string {
    const claims: any = this.authService.identityClaims;
    if (!claims) return 'User';
    return claims.name || claims.preferred_username || claims.email || 'Authenticated User';
  }

  fetchApiData() {
    this.http.get(environment.apiUrl + '/api/v1/users/me').subscribe({
      next: (data) => this.apiData = data,
      error: (err) => this.apiData = { error: 'Failed to access protected resource', details: err.message }
    });
  }

  logout() {
    this.authService.logout();
  }
}
