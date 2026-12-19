import { Component, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router } from '@angular/router';
import { AuthService } from '../../core/services/auth.service';

@Component({
  selector: 'app-login',
  standalone: true,
  imports: [ReactiveFormsModule],
  template: `
    <div class="login-page">
      <div class="login-card card">
        <div class="login-header">
          <div class="logo-badge">PS</div>
          <h1>ProjectSphere</h1>
          <p>Sign in to your platform or organization workspace</p>
        </div>

        @if (errorMsg()) {
          <div class="alert-error">{{ errorMsg() }}</div>
        }

        <form [formGroup]="form" (ngSubmit)="submit()">
          <div class="form-group">
            <label for="email">Work Email</label>
            <input id="email" type="email" formControlName="email" placeholder="you@company.com" />
            @if (form.controls.email.touched && form.controls.email.invalid) {
              <span class="field-error">Please enter a valid email address.</span>
            }
          </div>

          <div class="form-group">
            <label for="password">Password</label>
            <div class="password-wrapper">
              <input
                id="password"
                [type]="showPassword() ? 'text' : 'password'"
                formControlName="password"
                placeholder="Enter your password"
              />
              <button
                type="button"
                class="eye-btn"
                aria-label="Toggle password visibility"
                (click)="showPassword.set(!showPassword())"
              >
                {{ showPassword() ? '🙈' : '👁' }}
              </button>
            </div>
            @if (form.controls.password.touched && form.controls.password.invalid) {
              <span class="field-error">Password must be at least 6 characters.</span>
            }
          </div>

          <button class="btn btn-primary full-width" type="submit" [disabled]="loading()">
            {{ loading() ? 'Signing in...' : 'Sign In' }}
          </button>
        </form>
      </div>
    </div>
  `,
  styles: [`
    .login-page {
      min-height: 100vh; display: grid; place-items: center;
      background: linear-gradient(135deg, #0f172a 0%, #1e3a8a 100%);
      padding: 1rem;
    }
    .login-card { width: 100%; max-width: 410px; padding: 2rem; }
    .login-header { text-align: center; margin-bottom: 1.5rem; }
    .logo-badge {
      width: 48px; height: 48px; margin: 0 auto 0.75rem; border-radius: 12px;
      background: var(--ps-primary); color: #fff; font-weight: 800; font-size: 1.15rem;
      display: grid; place-items: center;
    }
    .login-header h1 { margin: 0; font-size: 1.5rem; }
    .login-header p { margin: 0.35rem 0 0; color: var(--ps-text-muted); font-size: 0.88rem; }
    .alert-error {
      background: var(--ps-danger-bg); color: var(--ps-danger);
      padding: 0.65rem 0.85rem; border-radius: 8px; margin-bottom: 1rem; font-weight: 600; font-size: 0.85rem;
    }
    .full-width { width: 100%; margin-top: 0.25rem; }
  `],
})
export class LoginComponent {
  private readonly fb = inject(FormBuilder);
  private readonly auth = inject(AuthService);
  private readonly router = inject(Router);

  readonly loading = signal(false);
  readonly errorMsg = signal('');
  readonly showPassword = signal(false);

  readonly form = this.fb.nonNullable.group({
    email: ['', [Validators.required, Validators.email]],
    password: ['', [Validators.required, Validators.minLength(6)]],
  });

  submit(): void {
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }
    this.loading.set(true);
    this.errorMsg.set('');

    const { email, password } = this.form.getRawValue();
    this.auth.login(email, password).subscribe({
      next: () => {
        this.loading.set(false);
        void this.router.navigate([this.auth.defaultRouteForRole()]);
      },
      error: (err) => {
        this.loading.set(false);
        if (err.status === 0) {
          this.errorMsg.set('Cannot reach the API server. Please check your connection.');
          return;
        }
        this.errorMsg.set(err.error?.error?.message || 'Invalid email or password');
      },
    });
  }
}
