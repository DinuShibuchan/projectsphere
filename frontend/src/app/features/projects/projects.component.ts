import { DatePipe } from '@angular/common';
import { Component, OnInit, inject, signal } from '@angular/core';
import { FormBuilder, FormsModule, ReactiveFormsModule, Validators } from '@angular/forms';
import { Project, ProjectMember, UserProfile } from '../../core/models/api.models';
import { ApiService } from '../../core/services/api.service';
import { AuthService } from '../../core/services/auth.service';
import { ToastService } from '../../core/services/toast.service';
import { WebSocketService } from '../../core/services/websocket.service';
import { PaginationComponent } from '../../shared/components/pagination.component';
import { SearchInputComponent } from '../../shared/components/search-input.component';
import { StatusBadgeComponent } from '../../shared/components/status-badge.component';
import { validateFormWithToast } from '../../shared/utils/form-validation';

@Component({
  selector: 'app-projects',
  standalone: true,
  imports: [ReactiveFormsModule, FormsModule, DatePipe, StatusBadgeComponent, PaginationComponent, SearchInputComponent],
  template: `
    <div class="page-header">
      <div>
        <h1>Projects</h1>
        <p>Plan initiatives, assign project managers, and manage team membership</p>
      </div>
      @if (canManage()) {
        <button class="btn btn-primary" (click)="openNewProject()">+ New Project</button>
      }
    </div>

    <div class="card">
      <div class="filters-bar">
        <app-search-input [(value)]="search" placeholder="Search projects..." (search)="load(1)" />
        <select [(ngModel)]="statusFilter" (change)="load(1)">
          <option value="">All Statuses</option>
          <option value="PLANNING">PLANNING</option>
          <option value="ACTIVE">ACTIVE</option>
          <option value="ON_HOLD">ON_HOLD</option>
          <option value="COMPLETED">COMPLETED</option>
          <option value="ARCHIVED">ARCHIVED</option>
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
        <div class="state-box">Loading projects...</div>
      } @else if (projects().length === 0) {
        <div class="state-box">No projects found.</div>
      } @else {
        <div class="table-wrapper">
          <table class="data-table">
            <thead>
              <tr>
                <th>Project</th>
                <th>Manager</th>
                <th>Priority</th>
                <th>Status</th>
                <th>Members</th>
                <th>Tasks</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              @for (p of projects(); track p.id) {
                <tr>
                  <td>
                    <strong>{{ p.name }}</strong>
                    @if (p.end_date) {
                      <div style="font-size:0.78rem; color:var(--ps-text-muted)">Due {{ p.end_date | date:'mediumDate' }}</div>
                    }
                  </td>
                  <td>{{ p.manager_name || 'Unassigned' }}</td>
                  <td><app-status-badge [value]="p.priority" /></td>
                  <td><app-status-badge [value]="p.status" /></td>
                  <td>{{ p.member_count }}</td>
                  <td>{{ p.task_count }}</td>
                  <td style="display:flex; gap:0.4rem;">
                    <button class="btn btn-secondary btn-sm" (click)="openMembers(p)">Members</button>
                    @if (canManage()) {
                      <button class="btn btn-secondary btn-sm" (click)="openEditProject(p)">Edit</button>
                      <button class="btn btn-danger btn-sm" (click)="deleteProject(p)">Delete</button>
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

    @if (showProjectModal()) {
      <div class="modal-backdrop">
        <div class="modal-card">
          <div class="modal-header">
            <h2>{{ editingId() ? 'Edit Project' : 'Create Project' }}</h2>
            <button class="btn btn-secondary btn-sm" (click)="showProjectModal.set(false)">Close</button>
          </div>
          <form [formGroup]="form" (ngSubmit)="saveProject()">
            <div class="form-group">
              <label>Project Name *</label>
              <input formControlName="name" />
              @if (form.controls.name.touched && form.controls.name.invalid) {
                <span class="field-error">Project Name is required (min 2 characters).</span>
              }
            </div>
            <div class="form-group">
              <label>Description</label>
              <textarea rows="3" formControlName="description"></textarea>
            </div>
            <div class="form-group">
              <label>Status</label>
              <select formControlName="status">
                <option value="PLANNING">PLANNING</option>
                <option value="ACTIVE">ACTIVE</option>
                <option value="ON_HOLD">ON_HOLD</option>
                <option value="COMPLETED">COMPLETED</option>
                <option value="ARCHIVED">ARCHIVED</option>
              </select>
            </div>
            <div class="form-group">
              <label>Priority</label>
              <select formControlName="priority">
                <option value="LOW">LOW</option>
                <option value="MEDIUM">MEDIUM</option>
                <option value="HIGH">HIGH</option>
                <option value="CRITICAL">CRITICAL</option>
              </select>
            </div>
            <div class="form-group">
              <label>Project Manager</label>
              <select formControlName="manager_id">
                <option value="">Unassigned</option>
                @for (u of orgUsers(); track u.id) {
                  <option [value]="u.id">{{ u.full_name }} ({{ u.role }})</option>
                }
              </select>
            </div>
            <div style="display:grid; grid-template-columns:1fr 1fr; gap:0.75rem;">
              <div class="form-group">
                <label>Start Date</label>
                <input type="date" formControlName="start_date" />
              </div>
              <div class="form-group">
                <label>End Date</label>
                <input type="date" formControlName="end_date" />
              </div>
            </div>
            <button class="btn btn-primary" type="submit" [disabled]="submitting()">
              {{ submitting() ? 'Saving...' : 'Save Project' }}
            </button>
          </form>
        </div>
      </div>
    }

    @if (selectedProject()) {
      <div class="modal-backdrop">
        <div class="modal-card">
          <div class="modal-header">
            <h2>Members: {{ selectedProject()!.name }}</h2>
            <button class="btn btn-secondary btn-sm" (click)="selectedProject.set(null)">Close</button>
          </div>

          @if (canManage()) {
            <div style="display:flex; gap:0.5rem; margin-bottom:1rem;">
              <select [(ngModel)]="newMemberId" style="flex:1; padding:0.45rem; border:1px solid var(--ps-border); border-radius:8px;">
                <option value="">Select user to add...</option>
                @for (u of orgUsers(); track u.id) {
                  <option [value]="u.id">{{ u.full_name }} ({{ u.role }})</option>
                }
              </select>
              <button class="btn btn-primary btn-sm" (click)="addMember()" [disabled]="!newMemberId">Add</button>
            </div>
          }

          @if (members().length === 0) {
            <div class="state-box">No members assigned yet.</div>
          } @else {
            <table class="data-table">
              <thead><tr><th>Name</th><th>Role</th><th>Action</th></tr></thead>
              <tbody>
                @for (m of members(); track m.id) {
                  <tr>
                    <td>
                      {{ m.full_name }}
                      @if (ws.isOnline(m.user_id)) {
                        <span style="margin-left:0.4rem; font-size:0.72rem; font-weight:700; color:var(--ps-success);">● Online</span>
                      }
                    </td>
                    <td>{{ m.role }}</td>
                    <td>
                      @if (canManage()) {
                        <button class="btn btn-danger btn-sm" (click)="removeMember(m.user_id)">Remove</button>
                      }
                    </td>
                  </tr>
                }
              </tbody>
            </table>
          }
        </div>
      </div>
    }
  `,
})
export class ProjectsComponent implements OnInit {
  private readonly api = inject(ApiService);
  private readonly auth = inject(AuthService);
  private readonly fb = inject(FormBuilder);
  private readonly toast = inject(ToastService);
  readonly ws = inject(WebSocketService);

  readonly projects = signal<Project[]>([]);
  readonly orgUsers = signal<UserProfile[]>([]);
  readonly members = signal<ProjectMember[]>([]);
  readonly selectedProject = signal<Project | null>(null);
  readonly loading = signal(true);
  readonly submitting = signal(false);
  readonly showProjectModal = signal(false);
  readonly editingId = signal<string | null>(null);
  readonly page = signal(1);
  readonly totalPages = signal(1);
  readonly total = signal(0);

  search = '';
  statusFilter = '';
  sortDir: 'desc' | 'asc' = 'desc';
  newMemberId = '';

  readonly form = this.fb.nonNullable.group({
    name: ['', [Validators.required, Validators.minLength(2)]],
    description: [''],
    status: ['ACTIVE'],
    priority: ['MEDIUM'],
    manager_id: [''],
    start_date: [''],
    end_date: [''],
  });

  canManage(): boolean {
    return this.auth.hasAnyRole(['ORG_ADMIN', 'PROJECT_MANAGER']);
  }

  ngOnInit(): void {
    this.load(1);
    if (this.canManage()) {
      this.api.getUsers({ page: 1, page_size: 100 }).subscribe({
        next: (res) => this.orgUsers.set(res.data),
      });
    }
  }

  load(p: number): void {
    this.loading.set(true);
    this.api.getProjects({ page: p, page_size: 10, search: this.search, status: this.statusFilter, sort_dir: this.sortDir }).subscribe({
      next: (res) => {
        this.projects.set(res.data);
        this.page.set(res.meta.page);
        this.totalPages.set(res.meta.total_pages);
        this.total.set(res.meta.total);
        this.loading.set(false);
      },
      error: () => this.loading.set(false),
    });
  }

  openNewProject(): void {
    this.editingId.set(null);
    this.form.reset({ name: '', description: '', status: 'ACTIVE', priority: 'MEDIUM', manager_id: '', start_date: '', end_date: '' });
    this.showProjectModal.set(true);
  }

  openEditProject(p: Project): void {
    this.editingId.set(p.id);
    this.form.patchValue({
      name: p.name,
      description: p.description,
      status: p.status,
      priority: p.priority,
      manager_id: p.manager_id || '',
      start_date: p.start_date ? p.start_date.slice(0, 10) : '',
      end_date: p.end_date ? p.end_date.slice(0, 10) : '',
    });
    this.showProjectModal.set(true);
  }

  saveProject(): void {
    const valid = validateFormWithToast(
      this.form,
      { name: 'Project Name', status: 'Status', priority: 'Priority' },
      this.toast
    );
    if (!valid) return;
    const raw = this.form.getRawValue();
    if (raw.start_date && raw.end_date && raw.end_date < raw.start_date) {
      this.toast.error('End Date cannot be earlier than Start Date.');
      return;
    }
    this.submitting.set(true);
    const payload: Record<string, unknown> = {
      name: raw.name,
      description: raw.description,
      status: raw.status,
      priority: raw.priority,
      manager_id: raw.manager_id || null,
      start_date: raw.start_date ? new Date(raw.start_date).toISOString() : null,
      end_date: raw.end_date ? new Date(raw.end_date).toISOString() : null,
    };

    const editId = this.editingId();
    const obs = editId ? this.api.updateProject(editId, payload) : this.api.createProject(payload);
    obs.subscribe({
      next: () => {
        this.submitting.set(false);
        this.toast.success(editId ? 'Project updated.' : 'Project created.');
        this.showProjectModal.set(false);
        this.load(this.page());
      },
      error: (err) => {
        this.submitting.set(false);
        this.toast.error(err.error?.error?.message || 'Failed to save project');
      },
    });
  }

  deleteProject(p: Project): void {
    if (!confirm(`Delete project "${p.name}"?`)) return;
    this.api.deleteProject(p.id).subscribe({
      next: () => {
        this.toast.success('Project deleted.');
        this.load(this.page());
      },
    });
  }

  openMembers(p: Project): void {
    this.selectedProject.set(p);
    this.api.getProjectMembers(p.id).subscribe({
      next: (res) => this.members.set(res.data),
    });
  }

  addMember(): void {
    const p = this.selectedProject();
    if (!p || !this.newMemberId) return;
    this.api.addProjectMember(p.id, this.newMemberId, 'MEMBER').subscribe({
      next: () => {
        this.toast.success('Member added.');
        this.newMemberId = '';
        this.openMembers(p);
        this.load(this.page());
      },
      error: (err) => this.toast.error(err.error?.error?.message || 'Failed to add member'),
    });
  }

  removeMember(userId: string): void {
    const p = this.selectedProject();
    if (!p) return;
    this.api.removeProjectMember(p.id, userId).subscribe({
      next: () => {
        this.toast.success('Member removed.');
        this.openMembers(p);
        this.load(this.page());
      },
    });
  }
}
