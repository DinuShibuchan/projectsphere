import { DatePipe } from '@angular/common';
import { Component, OnInit, inject, signal } from '@angular/core';
import { FormBuilder, FormsModule, ReactiveFormsModule, Validators } from '@angular/forms';
import { Tenant } from '../../core/models/api.models';
import { ApiService } from '../../core/services/api.service';
import { ToastService } from '../../core/services/toast.service';
import { PaginationComponent } from '../../shared/components/pagination.component';
import { SearchInputComponent } from '../../shared/components/search-input.component';
import { StatusBadgeComponent } from '../../shared/components/status-badge.component';
import { PASSWORD_POLICY_MSG, STRONG_PASSWORD_PATTERN, validateFormWithToast } from '../../shared/utils/form-validation';

@Component({
  selector: 'app-tenants',
  standalone: true,
  imports: [ReactiveFormsModule, FormsModule, DatePipe, StatusBadgeComponent, PaginationComponent, SearchInputComponent],
  template: `
    <div class="page-header">
      <div>
        <h1>Organizations (Tenants)</h1>
        <p>Register new organizations with their initial Admin and manage tenant status</p>
      </div>
      <button class="btn btn-primary" (click)="showModal.set(true)">+ New Organization</button>
    </div>

    <div class="card">
      <div class="filters-bar">
        <app-search-input [(value)]="search" placeholder="Search name, slug, email..." (search)="load(1)" />
        <select [(ngModel)]="statusFilter" (change)="load(1)">
          <option value="">All Statuses</option>
          <option value="ACTIVE">ACTIVE</option>
          <option value="SUSPENDED">SUSPENDED</option>
        </select>
        <select [(ngModel)]="sortDir" (change)="load(1)">
          <option value="desc">Newest First</option>
          <option value="asc">Oldest First</option>
        </select>
        @if (search || statusFilter || sortDir !== 'desc') {
          <button class="btn btn-secondary" (click)="search = ''; statusFilter = ''; sortDir = 'desc'; load(1)">Remove Filter</button>
        }
      </div>

      @if (loading()) {
        <div class="state-box">Loading organizations...</div>
      } @else if (tenants().length === 0) {
        <div class="state-box">No organizations found.</div>
      } @else {
        <div class="table-wrapper">
          <table class="data-table">
            <thead>
              <tr>
                <th>Name</th>
                <th>Slug</th>
                <th>Contact Email</th>
                <th>Users</th>
                <th>Status</th>
                <th>Created</th>
                <th>Action</th>
              </tr>
            </thead>
            <tbody>
              @for (t of tenants(); track t.id) {
                <tr>
                  <td><strong>{{ t.name }}</strong></td>
                  <td><code>{{ t.slug }}</code></td>
                  <td>{{ t.contact_email }}</td>
                  <td>{{ t.user_count ?? 0 }}</td>
                  <td><app-status-badge [value]="t.status" /></td>
                  <td>{{ t.created_at | date:'mediumDate' }}</td>
                  <td>
                    @if (t.status === 'ACTIVE') {
                      <button class="btn btn-danger btn-sm" (click)="toggleStatus(t, 'SUSPENDED')">Suspend</button>
                    } @else {
                      <button class="btn btn-primary btn-sm" (click)="toggleStatus(t, 'ACTIVE')">Activate</button>
                    }
                  </td>
                </tr>
              }
            </tbody>
          </table>
        </div>
        <app-pagination [page]="page()" [totalPages]="totalPages()" [total]="total()" (pageChange)="load($event)" />
      }
    </div>

    @if (showModal()) {
      <div class="modal-backdrop">
        <div class="modal-card">
          <div class="modal-header">
            <h2>Register Organization</h2>
            <button class="btn btn-secondary btn-sm" (click)="showModal.set(false)">Close</button>
          </div>
          <form [formGroup]="form" (ngSubmit)="createTenant()">
            <div class="form-group">
              <label>Organization Name *</label>
              <input formControlName="name" placeholder="Acme Corp" />
              @if (form.controls.name.touched && form.controls.name.invalid) {
                <span class="field-error">Organization Name is required (min 2 characters).</span>
              }
            </div>
            <div class="form-group">
              <label>Slug (alphanumeric, unique) *</label>
              <input formControlName="slug" placeholder="acmecorp" />
              @if (form.controls.slug.touched && form.controls.slug.invalid) {
                <span class="field-error">Slug is required and must be alphanumeric (no spaces/symbols).</span>
              }
            </div>
            <div class="form-group">
              <label>Contact Email *</label>
              <input type="email" formControlName="contact_email" placeholder="contact@acme.com" />
              @if (form.controls.contact_email.touched && form.controls.contact_email.invalid) {
                <span class="field-error">A valid Contact Email is required.</span>
              }
            </div>
            <div class="form-group">
              <label>Contact Phone</label>
              <input formControlName="contact_phone" placeholder="+1 555 0100" />
            </div>
            <hr />
            <div class="form-group">
              <label>Initial Org Admin Name *</label>
              <input formControlName="admin_name" placeholder="Jane Doe" />
              @if (form.controls.admin_name.touched && form.controls.admin_name.invalid) {
                <span class="field-error">Initial Org Admin Name is required (min 2 characters).</span>
              }
            </div>
            <div class="form-group">
              <label>Initial Org Admin Email *</label>
              <input type="email" formControlName="admin_email" placeholder="jane@acme.com" />
              @if (form.controls.admin_email.touched && form.controls.admin_email.invalid) {
                <span class="field-error">A valid Initial Org Admin Email is required.</span>
              }
            </div>
            <div class="form-group">
              <label>Initial Org Admin Password (min 8 chars, 1 uppercase, 1 number, 1 symbol) *</label>
              <div class="password-wrapper">
                <input [type]="showPassword() ? 'text' : 'password'" formControlName="admin_password" />
                <button
                  type="button"
                  class="eye-btn"
                  aria-label="Toggle password visibility"
                  (click)="showPassword.set(!showPassword())"
                >
                  {{ showPassword() ? '🙈' : '👁' }}
                </button>
              </div>
              @if (form.controls.admin_password.touched && form.controls.admin_password.invalid) {
                <span class="field-error">{{ passwordPolicyMsg }}</span>
              }
            </div>
            <button class="btn btn-primary" type="submit" [disabled]="submitting()">
              {{ submitting() ? 'Creating...' : 'Create Organization' }}
            </button>
          </form>
        </div>
      </div>
    }
  `,
})
export class TenantsComponent implements OnInit {
  private readonly api = inject(ApiService);
  private readonly fb = inject(FormBuilder);
  private readonly toast = inject(ToastService);

  readonly tenants = signal<Tenant[]>([]);
  readonly loading = signal(true);
  readonly submitting = signal(false);
  readonly showModal = signal(false);
  readonly showPassword = signal(false);
  readonly passwordPolicyMsg = PASSWORD_POLICY_MSG;
  readonly page = signal(1);
  readonly totalPages = signal(1);
  readonly total = signal(0);

  search = '';
  statusFilter = '';
  sortDir: 'desc' | 'asc' = 'desc';

  readonly form = this.fb.nonNullable.group({
    name: ['', [Validators.required, Validators.minLength(2)]],
    slug: ['', [Validators.required, Validators.pattern(/^[a-zA-Z0-9]+$/)]],
    contact_email: ['', [Validators.required, Validators.email]],
    contact_phone: [''],
    admin_name: ['', [Validators.required, Validators.minLength(2)]],
    admin_email: ['', [Validators.required, Validators.email]],
    admin_password: ['', [Validators.required, Validators.pattern(STRONG_PASSWORD_PATTERN)]],
  });

  ngOnInit(): void {
    this.load(1);
  }

  load(p: number): void {
    this.loading.set(true);
    this.api.getTenants({ page: p, page_size: 10, search: this.search, status: this.statusFilter, sort_dir: this.sortDir }).subscribe({
      next: (res) => {
        this.tenants.set(res.data);
        this.page.set(res.meta.page);
        this.totalPages.set(res.meta.total_pages);
        this.total.set(res.meta.total);
        this.loading.set(false);
      },
      error: () => this.loading.set(false),
    });
  }

  createTenant(): void {
    const valid = validateFormWithToast(
      this.form,
      {
        name: 'Organization Name',
        slug: 'Slug',
        contact_email: 'Contact Email',
        admin_name: 'Initial Org Admin Name',
        admin_email: 'Initial Org Admin Email',
        admin_password: 'Initial Org Admin Password',
      },
      this.toast
    );
    if (!valid) return;
    this.submitting.set(true);
    this.api.createTenant(this.form.getRawValue()).subscribe({
      next: () => {
        this.submitting.set(false);
        this.showModal.set(false);
        this.form.reset();
        this.toast.success('Organization and initial Admin created.');
        this.load(1);
      },
      error: (err) => {
        this.submitting.set(false);
        this.toast.error(err.error?.error?.message || 'Failed to create organization');
      },
    });
  }

  toggleStatus(t: Tenant, status: 'ACTIVE' | 'SUSPENDED'): void {
    this.api.updateTenantStatus(t.id, status).subscribe({
      next: () => {
        this.toast.success(`Organization ${status === 'ACTIVE' ? 'activated' : 'suspended'}.`);
        this.load(this.page());
      },
    });
  }
}
