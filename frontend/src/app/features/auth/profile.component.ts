import { DatePipe } from '@angular/common';
import { Component, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { ApiService } from '../../core/services/api.service';
import { AuthService } from '../../core/services/auth.service';
import { ToastService } from '../../core/services/toast.service';
import { PASSWORD_POLICY_MSG, STRONG_PASSWORD_PATTERN, validateFormWithToast } from '../../shared/utils/form-validation';

@Component({
  selector: 'app-profile',
  standalone: true,
  imports: [ReactiveFormsModule, DatePipe],
  template: `
    <div class="page-header">
      <div>
        <h1>My Profile</h1>
        <p>View your account details and update your password</p>
      </div>
    </div>

    <div class="profile-grid">
      <div class="card">
        <h3>Account Information</h3>
        @if (auth.user()) {
          <table class="data-table">
            <tbody>
              <tr><th>Full Name</th><td>{{ auth.user()!.full_name }}</td></tr>
              <tr><th>Email</th><td>{{ auth.user()!.email }}</td></tr>
              <tr><th>Role</th><td><strong>{{ auth.user()!.role }}</strong></td></tr>
              @if (auth.user()!.tenant_name) {
                <tr><th>Organization</th><td>{{ auth.user()!.tenant_name }}</td></tr>
              }
              <tr><th>Member Since</th><td>{{ auth.user()!.created_at | date:'mediumDate' }}</td></tr>
            </tbody>
          </table>
        }
      </div>

      <div class="card">
        <h3>Change Password</h3>
        <form [formGroup]="form" (ngSubmit)="submit()">
          <div class="form-group">
            <label>Current Password *</label>
            <div class="password-wrapper">
              <input [type]="showCurrent() ? 'text' : 'password'" formControlName="current_password" />
              <button type="button" class="eye-btn" aria-label="Toggle current password" (click)="showCurrent.set(!showCurrent())">
                {{ showCurrent() ? '🙈' : '👁' }}
              </button>
            </div>
            @if (form.controls.current_password.touched && form.controls.current_password.invalid) {
              <span class="field-error">Current Password is required.</span>
            }
          </div>

          <div class="form-group">
            <label>New Password (min 8 chars, 1 uppercase, 1 number, 1 symbol) *</label>
            <div class="password-wrapper">
              <input [type]="showNew() ? 'text' : 'password'" formControlName="new_password" />
              <button type="button" class="eye-btn" aria-label="Toggle new password" (click)="showNew.set(!showNew())">
                {{ showNew() ? '🙈' : '👁' }}
              </button>
            </div>
            @if (form.controls.new_password.touched && form.controls.new_password.invalid) {
              <span class="field-error">{{ passwordPolicyMsg }}</span>
            }
          </div>

          <button class="btn btn-primary" type="submit" [disabled]="submitting()">
            {{ submitting() ? 'Updating...' : 'Update Password' }}
          </button>
        </form>
      </div>
    </div>
  `,
  styles: [`
    .profile-grid {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(320px, 1fr));
      gap: 1.25rem;
    }
    h3 { margin-top: 0; }
  `],
})
export class ProfileComponent {
  readonly auth = inject(AuthService);
  private readonly api = inject(ApiService);
  private readonly fb = inject(FormBuilder);
  private readonly toast = inject(ToastService);

  readonly submitting = signal(false);
  readonly showCurrent = signal(false);
  readonly showNew = signal(false);
  readonly passwordPolicyMsg = PASSWORD_POLICY_MSG;

  readonly form = this.fb.nonNullable.group({
    current_password: ['', Validators.required],
    new_password: ['', [Validators.required, Validators.pattern(STRONG_PASSWORD_PATTERN)]],
  });

  submit(): void {
    const valid = validateFormWithToast(
      this.form,
      { current_password: 'Current Password', new_password: 'New Password' },
      this.toast
    );
    if (!valid) return;
    this.submitting.set(true);
    const { current_password, new_password } = this.form.getRawValue();
    this.api.changePassword(current_password, new_password).subscribe({
      next: () => {
        this.submitting.set(false);
        this.form.reset();
        this.toast.success('Password updated successfully.');
      },
      error: (err) => {
        this.submitting.set(false);
        this.toast.error(err.error?.error?.message || 'Failed to update password');
      },
    });
  }
}
