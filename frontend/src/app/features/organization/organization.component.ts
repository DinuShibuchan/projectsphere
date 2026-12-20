import { Component, OnInit, inject, signal } from '@angular/core';
import { FormBuilder, FormsModule, ReactiveFormsModule, Validators } from '@angular/forms';
import { UserProfile } from '../../core/models/api.models';
import { ApiService } from '../../core/services/api.service';
import { ToastService } from '../../core/services/toast.service';
import { WebSocketService } from '../../core/services/websocket.service';
import { PaginationComponent } from '../../shared/components/pagination.component';
import { SearchInputComponent } from '../../shared/components/search-input.component';
import { StatusBadgeComponent } from '../../shared/components/status-badge.component';
import { PASSWORD_POLICY_MSG, STRONG_PASSWORD_PATTERN, validateFormWithToast } from '../../shared/utils/form-validation';

@Component({
  selector: 'app-organization',
  standalone: true,
  imports: [ReactiveFormsModule, FormsModule, StatusBadgeComponent, PaginationComponent, SearchInputComponent],
  template: `
    <div class="page-header">
      <div>
        <h1>Organization & Users</h1>
        <p>Manage company details, team members, and workspace roles</p>
      </div>
      <button class="btn btn-primary" (click)="openNewUser()">+ Add User</button>
    </div>

    <div class="card" style="margin-bottom: 1.25rem;">
      <h3>Organization Details</h3>
      <form [formGroup]="orgForm" (ngSubmit)="saveOrg()" class="org-grid">
        <div class="form-group">
          <label>Company Name</label>
          <input formControlName="name" />
        </div>
        <div class="form-group">
          <label>Contact Email</label>
          <input type="email" formControlName="contact_email" />
        </div>
        <div class="form-group">
          <label>Contact Phone</label>
          <input formControlName="contact_phone" />
        </div>
        <div style="align-self: end; margin-bottom: 1rem;">
          <button class="btn btn-primary" type="submit" [disabled]="submittingOrg()">
            {{ submittingOrg() ? 'Saving...' : 'Save Profile' }}
          </button>
        </div>
      </form>
    </div>

    <div class="card">
      <div class="filters-bar">
        <app-search-input [(value)]="search" placeholder="Search name or email..." (search)="loadUsers(1)" />
        <select [(ngModel)]="roleFilter" (change)="loadUsers(1)">
          <option value="">All Roles</option>
          <option value="ORG_ADMIN">ORG_ADMIN</option>
          <option value="PROJECT_MANAGER">PROJECT_MANAGER</option>
          <option value="TEAM_MEMBER">TEAM_MEMBER</option>
        </select>
        <select [(ngModel)]="sortDir" (change)="loadUsers(1)">
          <option value="desc">Newest First</option>
          <option value="asc">Oldest First</option>
        </select>
        @if (search || roleFilter || sortDir !== 'desc') {
          <button class="btn btn-secondary" (click)="search = ''; roleFilter = ''; sortDir = 'desc'; loadUsers(1)">Remove Filter</button>
        }
      </div>

      @if (loading()) {
        <div class="state-box">Loading users...</div>
      } @else if (users().length === 0) {
        <div class="state-box">No users found.</div>
      } @else {
        <div class="table-wrapper">
          <table class="data-table">
            <thead>
              <tr><th>Name</th><th>Email</th><th>Role</th><th>Status</th><th>Actions</th></tr>
            </thead>
            <tbody>
              @for (u of users(); track u.id) {
                <tr>
                  <td>
                    <strong>{{ u.full_name }}</strong>
                    @if (ws.isOnline(u.id)) {
                      <span class="online-tag">● Online</span>
                    }
                  </td>
                  <td>{{ u.email }}</td>
                  <td>{{ u.role }}</td>
                  <td><app-status-badge [value]="u.is_active ? 'ACTIVE' : 'INACTIVE'" /></td>
                  <td style="display:flex; gap:0.4rem;">
                    <button class="btn btn-secondary btn-sm" (click)="openEditUser(u)">Edit</button>
                    <button class="btn btn-sm" [class]="u.is_active ? 'btn-danger' : 'btn-primary'" (click)="toggleUser(u)">
                      {{ u.is_active ? 'Deactivate' : 'Activate' }}
                    </button>
                  </td>
                </tr>
              }
            </tbody>
          </table>
        </div>
        <app-pagination [page]="page()" [totalPages]="totalPages()" [total]="total()" (pageChange)="loadUsers($event)" />
      }
    </div>

    @if (showUserModal()) {
      <div class="modal-backdrop">
        <div class="modal-card">
          <div class="modal-header">
            <h2>{{ editingUserId() ? 'Edit User' : 'Add Organization User' }}</h2>
            <button class="btn btn-secondary btn-sm" (click)="showUserModal.set(false)">Close</button>
          </div>
          <form [formGroup]="userForm" (ngSubmit)="saveUser()">
            <div class="form-group">
              <label>Full Name *</label>
              <input formControlName="full_name" />
              @if (userForm.controls.full_name.touched && userForm.controls.full_name.invalid) {
                <span class="field-error">Full Name is required (min 2 characters).</span>
              }
            </div>
            @if (!editingUserId()) {
              <div class="form-group">
                <label>Email *</label>
                <input type="email" formControlName="email" />
                @if (userForm.controls.email.touched && userForm.controls.email.invalid) {
                  <span class="field-error">A valid Email is required.</span>
                }
              </div>
              <div class="form-group">
                <label>Temporary Password (min 8 chars, 1 uppercase, 1 number, 1 symbol) *</label>
                <div class="password-wrapper">
                  <input [type]="showPassword() ? 'text' : 'password'" formControlName="password" />
                  <button
                    type="button"
                    class="eye-btn"
                    aria-label="Toggle password visibility"
                    (click)="showPassword.set(!showPassword())"
                  >
                    {{ showPassword() ? '🙈' : '👁' }}
                  </button>
                </div>
                @if (userForm.controls.password.touched && userForm.controls.password.invalid) {
                  <span class="field-error">{{ passwordPolicyMsg }}</span>
                }
              </div>
            }
            <div class="form-group">
              <label>Role *</label>
              <select formControlName="role">
                <option value="ORG_ADMIN">ORG_ADMIN</option>
                <option value="PROJECT_MANAGER">PROJECT_MANAGER</option>
                <option value="TEAM_MEMBER">TEAM_MEMBER</option>
              </select>
            </div>
            <button class="btn btn-primary" type="submit" [disabled]="submittingUser()">
              {{ submittingUser() ? 'Saving...' : 'Save User' }}
            </button>
          </form>
        </div>
      </div>
    }
  `,
  styles: [`
    h3 { margin-top: 0; }
    .org-grid {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
      gap: 0.75rem;
    }
    .online-tag {
      margin-left: 0.45rem;
      font-size: 0.72rem;
      font-weight: 700;
      color: var(--ps-success);
    }
  `],
})
export class OrganizationComponent implements OnInit {
  private readonly api = inject(ApiService);
  private readonly fb = inject(FormBuilder);
  private readonly toast = inject(ToastService);
  readonly ws = inject(WebSocketService);

  readonly users = signal<UserProfile[]>([]);
  readonly loading = signal(true);
  readonly submittingOrg = signal(false);
  readonly submittingUser = signal(false);
  readonly showUserModal = signal(false);
  readonly showPassword = signal(false);
  readonly passwordPolicyMsg = PASSWORD_POLICY_MSG;
  readonly editingUserId = signal<string | null>(null);
  readonly page = signal(1);
  readonly totalPages = signal(1);
  readonly total = signal(0);

  search = '';
  roleFilter = '';
  sortDir: 'desc' | 'asc' = 'desc';

  readonly orgForm = this.fb.nonNullable.group({
    name: ['', [Validators.required, Validators.minLength(2)]],
    contact_email: ['', [Validators.required, Validators.email]],
    contact_phone: [''],
  });

  readonly userForm = this.fb.nonNullable.group({
    full_name: ['', [Validators.required, Validators.minLength(2)]],
    email: ['', [Validators.required, Validators.email]],
    password: ['', [Validators.pattern(STRONG_PASSWORD_PATTERN)]],
    role: ['TEAM_MEMBER', [Validators.required]],
  });

  ngOnInit(): void {
    this.api.getOrganization().subscribe({
      next: (res) => {
        this.orgForm.patchValue({
          name: res.data.name,
          contact_email: res.data.contact_email,
          contact_phone: res.data.contact_phone || '',
        });
      },
    });
    this.loadUsers(1);
  }

  saveOrg(): void {
    const valid = validateFormWithToast(
      this.orgForm,
      { name: 'Company Name', contact_email: 'Contact Email' },
      this.toast
    );
    if (!valid) return;
    this.submittingOrg.set(true);
    this.api.updateOrganization(this.orgForm.getRawValue()).subscribe({
      next: () => {
        this.submittingOrg.set(false);
        this.toast.success('Organization profile updated.');
      },
      error: () => this.submittingOrg.set(false),
    });
  }

  loadUsers(p: number): void {
    this.loading.set(true);
    this.api.getUsers({ page: p, page_size: 10, search: this.search, role: this.roleFilter, sort_dir: this.sortDir }).subscribe({
      next: (res) => {
        this.users.set(res.data);
        this.page.set(res.meta.page);
        this.totalPages.set(res.meta.total_pages);
        this.total.set(res.meta.total);
        this.loading.set(false);
      },
      error: () => this.loading.set(false),
    });
  }

  openNewUser(): void {
    this.editingUserId.set(null);
    this.userForm.reset({ full_name: '', email: '', password: '', role: 'TEAM_MEMBER' });
    this.userForm.controls.email.setValidators([Validators.required, Validators.email]);
    this.userForm.controls.password.setValidators([Validators.required, Validators.pattern(STRONG_PASSWORD_PATTERN)]);
    this.userForm.updateValueAndValidity();
    this.showUserModal.set(true);
  }

  openEditUser(u: UserProfile): void {
    this.editingUserId.set(u.id);
    this.userForm.patchValue({ full_name: u.full_name, email: u.email, password: '', role: u.role });
    this.userForm.controls.email.clearValidators();
    this.userForm.controls.password.clearValidators();
    this.userForm.controls.email.updateValueAndValidity();
    this.userForm.controls.password.updateValueAndValidity();
    this.showUserModal.set(true);
  }

  saveUser(): void {
    const valid = validateFormWithToast(
      this.userForm,
      {
        full_name: 'Full Name',
        email: 'Email',
        password: 'Temporary Password',
        role: 'Role',
      },
      this.toast
    );
    if (!valid) return;
    this.submittingUser.set(true);
    const v = this.userForm.getRawValue();
    const editId = this.editingUserId();
    if (editId) {
      this.api.updateUser(editId, { full_name: v.full_name, role: v.role }).subscribe({
        next: () => {
          this.submittingUser.set(false);
          this.toast.success('User updated.');
          this.showUserModal.set(false);
          this.loadUsers(this.page());
        },
        error: () => this.submittingUser.set(false),
      });
    } else {
      this.api.createUser(v).subscribe({
        next: () => {
          this.submittingUser.set(false);
          this.toast.success('User created.');
          this.showUserModal.set(false);
          this.loadUsers(1);
        },
        error: (err) => {
          this.submittingUser.set(false);
          this.toast.error(err.error?.error?.message || 'Failed to create user');
        },
      });
    }
  }

  toggleUser(u: UserProfile): void {
    this.api.updateUserStatus(u.id, !u.is_active).subscribe({
      next: () => {
        this.toast.success(`User ${!u.is_active ? 'activated' : 'deactivated'}.`);
        this.loadUsers(this.page());
      },
      error: (err) => this.toast.error(err.error?.error?.message || 'Failed to update status'),
    });
  }
}
