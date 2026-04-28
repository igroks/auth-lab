import { Component, OnInit, inject } from '@angular/core';
import { Router } from '@angular/router';
import { AuthService } from '../../core/auth/auth.service';

@Component({
  selector: 'app-callback',
  standalone: true,
  template: `
    <div style="display: flex; justify-content: center; align-items: center; height: 100vh;">
      <h2>Authenticating...</h2>
    </div>
  `
})
export class CallbackComponent implements OnInit {
  private authService = inject(AuthService);
  private router = inject(Router);

  ngOnInit(): void {
    setTimeout(() => {
      if (this.authService.isLoggedIn) {
        this.router.navigate(['/dashboard']);
      } else {
        this.router.navigate(['/']);
      }
    }, 1500);
  }
}
