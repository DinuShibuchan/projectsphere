import { DatePipe } from '@angular/common';
import { Component, OnInit, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormBuilder, FormsModule, ReactiveFormsModule, Validators } from '@angular/forms';
import { ActivatedRoute } from '@angular/router';
import { Project, Task, TaskAttachment, TaskComment, TaskStatus, UserProfile } from '../../core/models/api.models';
import { ApiService } from '../../core/services/api.service';
import { AuthService } from '../../core/services/auth.service';
import { ToastService } from '../../core/services/toast.service';
import { WebSocketService } from '../../core/services/websocket.service';
import { PaginationComponent } from '../../shared/components/pagination.component';
import { SearchInputComponent } from '../../shared/components/search-input.component';
import { StatusBadgeComponent } from '../../shared/components/status-badge.component';
import { exportToCsv } from '../../shared/utils/csv-export';
import { validateFormWithToast } from '../../shared/utils/form-validation';

@Component({
  selector: 'app-tasks',
  standalone: true,
  imports: [ReactiveFormsModule, FormsModule, DatePipe, StatusBadgeComponent, PaginationComponent, SearchInputComponent],
  template: `
    <div class="page-header">
      <div>
        <h1>{{ myOnly ? 'My Tasks' : 'All Tasks' }}</h1>
        <p>{{ myOnly ? 'Track and update tasks assigned to you' : 'Manage tasks, assignments, comments, and deliverables' }}</p>
      </div>
      <div style="display:flex; gap:0.5rem; flex-wrap:wrap;">
        <button class="btn btn-secondary" (click)="viewMode.set(viewMode() === 'table' ? 'board' : 'table')">
          {{ viewMode() === 'table' ? 'Kanban Board' : 'Table View' }}
        </button>
        <button class="btn btn-secondary" (click)="exportCsv()" [disabled]="tasks().length === 0">Export CSV</button>
        @if (canManage() && !myOnly) {
          <button class="btn btn-primary" (click)="openNewTask()">+ New Task</button>
        }
      </div>
    </div>

    <div class="card">
      <div class="filters-bar">
        <app-search-input [(value)]="search" placeholder="Search tasks..." (search)="load(1)" />
        <select [(ngModel)]="statusFilter" (change)="load(1)">
          <option value="">All Statuses</option>
          <option value="TODO">TODO</option>
          <option value="IN_PROGRESS">IN_PROGRESS</option>
          <option value="IN_REVIEW">IN_REVIEW</option>
          <option value="DONE">DONE</option>
        </select>
        <select [(ngModel)]="priorityFilter" (change)="load(1)">
          <option value="">All Priorities</option>
          <option value="LOW">LOW</option>
          <option value="MEDIUM">MEDIUM</option>
          <option value="HIGH">HIGH</option>
          <option value="CRITICAL">CRITICAL</option>
        </select>
        <select [(ngModel)]="sortDir" (change)="load(1)">
          <option value="desc">Newest First</option>
          <option value="asc">Oldest First</option>
        </select>
        @if (search || statusFilter || priorityFilter || sortDir !== 'desc') {
          <button class="btn btn-secondary" (click)="search = ''; statusFilter = ''; priorityFilter = ''; sortDir = 'desc'; load(1)">Remove Filter</button>
        }
      </div>

      @if (loading()) {
        <div class="state-box">Loading tasks...</div>
      } @else if (tasks().length === 0) {
        <div class="state-box">No tasks found.</div>
      } @else if (viewMode() === 'board') {
        <div class="kanban-board">
          @for (col of kanbanColumns; track col) {
            <div
              class="kanban-col"
              [class.drag-over]="dragOverCol() === col"
              (dragover)="onDragOver($event, col)"
              (dragleave)="onDragLeave(col)"
              (drop)="onDrop($event, col)"
            >
              <div class="kanban-col-header">
                <span>{{ col.replace('_', ' ') }}</span>
                <span class="col-count">{{ tasksByStatus(col).length }}</span>
              </div>
              @for (t of tasksByStatus(col); track t.id) {
                <div
                  class="kanban-card"
                  draggable="true"
                  [class.dragging]="draggedTask()?.id === t.id"
                  (dragstart)="onDragStart($event, t)"
                  (dragend)="onDragEnd()"
                >
                  <div class="kanban-card-top">
                    <app-status-badge [value]="t.priority" />
                    <small style="color:var(--ps-text-muted)">{{ t.project_name || '' }}</small>
                  </div>
                  <div class="kanban-title" (click)="openDetail(t)">{{ t.title }}</div>
                  <div class="kanban-meta">{{ t.assignee_name || 'Unassigned' }}</div>
                  <div class="kanban-actions">
                    <select [ngModel]="t.status" (ngModelChange)="changeStatus(t, $event)" class="status-select">
                      <option value="TODO">TODO</option>
                      <option value="IN_PROGRESS">IN_PROGRESS</option>
                      <option value="IN_REVIEW">IN_REVIEW</option>
                      <option value="DONE">DONE</option>
                    </select>
                    <button class="btn btn-secondary btn-sm" (click)="openDetail(t)">Details</button>
                  </div>
                </div>
              } @empty {
                <div class="kanban-empty">No tasks</div>
              }
            </div>
          }
        </div>
      } @else {
        <div class="table-wrapper">
          <table class="data-table">
            <thead>
              <tr>
                <th>Title</th>
                <th>Project</th>
                <th>Assignee</th>
                <th>Priority</th>
                <th>Status</th>
                <th>Due Date</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              @for (t of tasks(); track t.id) {
                <tr>
                  <td><strong>{{ t.title }}</strong></td>
                  <td>{{ t.project_name || '-' }}</td>
                  <td>{{ t.assignee_name || 'Unassigned' }}</td>
                  <td><app-status-badge [value]="t.priority" /></td>
                  <td>
                    <select [ngModel]="t.status" (ngModelChange)="changeStatus(t, $event)" class="status-select">
                      <option value="TODO">TODO</option>
                      <option value="IN_PROGRESS">IN_PROGRESS</option>
                      <option value="IN_REVIEW">IN_REVIEW</option>
                      <option value="DONE">DONE</option>
                    </select>
                  </td>
                  <td>{{ t.due_date ? (t.due_date | date:'mediumDate') : '-' }}</td>
                  <td style="display:flex; gap:0.4rem;">
                    <button class="btn btn-secondary btn-sm" (click)="openDetail(t)">Details</button>
                    @if (canManage()) {
                      <button class="btn btn-secondary btn-sm" (click)="openEditTask(t)">Edit</button>
                      <button class="btn btn-danger btn-sm" (click)="deleteTask(t)">Delete</button>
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

    @if (showCreateModal()) {
      <div class="modal-backdrop">
        <div class="modal-card">
          <div class="modal-header">
            <h2>{{ editingTaskId() ? 'Edit Task' : 'Create Task' }}</h2>
            <button class="btn btn-secondary btn-sm" (click)="showCreateModal.set(false)">Close</button>
          </div>
          <form [formGroup]="form" (ngSubmit)="saveTask()">
            @if (!editingTaskId()) {
              <div class="form-group">
                <label>Project *</label>
                <select formControlName="project_id">
                  <option value="">Select project...</option>
                  @for (p of projects(); track p.id) {
                    <option [value]="p.id">{{ p.name }}</option>
                  }
                </select>
                @if (form.controls.project_id.touched && form.controls.project_id.invalid) {
                  <span class="field-error">Please select a Project.</span>
                }
              </div>
            }
            <div class="form-group">
              <label>Task Title *</label>
              <input formControlName="title" />
              @if (form.controls.title.touched && form.controls.title.invalid) {
                <span class="field-error">Task Title is required (min 2 characters).</span>
              }
            </div>
            <div class="form-group">
              <label>Description</label>
              <textarea rows="3" formControlName="description"></textarea>
            </div>
            @if (editingTaskId()) {
              <div class="form-group">
                <label>Status</label>
                <select formControlName="status">
                  <option value="TODO">TODO</option>
                  <option value="IN_PROGRESS">IN_PROGRESS</option>
                  <option value="IN_REVIEW">IN_REVIEW</option>
                  <option value="DONE">DONE</option>
                </select>
              </div>
            }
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
              <label>Assignee</label>
              <select formControlName="assignee_id">
                <option value="">Unassigned</option>
                @for (u of orgUsers(); track u.id) {
                  <option [value]="u.id">{{ u.full_name }}</option>
                }
              </select>
            </div>
            <div class="form-group">
              <label>Due Date</label>
              <input type="date" formControlName="due_date" />
            </div>
            <button class="btn btn-primary" type="submit" [disabled]="submitting()">
              {{ submitting() ? 'Saving...' : (editingTaskId() ? 'Update Task' : 'Create Task') }}
            </button>
          </form>
        </div>
      </div>
    }

    @if (activeTask()) {
      <div class="modal-backdrop">
        <div class="modal-card" style="max-width: 660px;">
          <div class="modal-header">
            <h2>{{ activeTask()!.title }}</h2>
            <button class="btn btn-secondary btn-sm" (click)="activeTask.set(null)">Close</button>
          </div>
          <p style="color:var(--ps-text-muted)">{{ activeTask()!.description || 'No description provided.' }}</p>

          <hr />
          <h3>Comments</h3>
          <div class="comments-list">
            @for (c of comments(); track c.id) {
              <div class="comment-item">
                <strong>{{ c.author_name }}</strong>
                <span class="comment-date">{{ c.created_at | date:'short' }}</span>
                <div>{{ c.body }}</div>
              </div>
            } @empty {
              <div style="color:var(--ps-text-muted); margin-bottom:0.75rem;">No comments yet.</div>
            }
          </div>
          <div style="display:flex; gap:0.5rem; margin-bottom:1.25rem;">
            <input type="text" [(ngModel)]="newComment" placeholder="Write a comment..." style="flex:1; padding:0.5rem; border:1px solid var(--ps-border); border-radius:8px;" />
            <button class="btn btn-primary btn-sm" (click)="postComment()" [disabled]="!newComment.trim()">Post</button>
          </div>

          <hr />
          <h3>Attachments</h3>
          <div style="margin-bottom:0.75rem;">
            <input type="file" (change)="onFileSelected($event)" />
          </div>
          @for (a of attachments(); track a.id) {
            <div class="attachment-row">
              <span>{{ a.original_name }} ({{ (a.size_bytes / 1024).toFixed(1) }} KB)</span>
              <div style="display:flex; gap:0.4rem;">
                <button class="btn btn-secondary btn-sm" (click)="downloadAttachment(a)">Download</button>
                <button class="btn btn-danger btn-sm" (click)="deleteAttachment(a)">Delete</button>
              </div>
            </div>
          } @empty {
            <div style="color:var(--ps-text-muted);">No attachments uploaded.</div>
          }
        </div>
      </div>
    }
  `,
  styles: [`
    .status-select {
      padding: 0.25rem 0.5rem;
      border: 1px solid var(--ps-border);
      border-radius: 6px;
      font-size: 0.8rem;
      background: #fff;
    }
    .comments-list { max-height: 180px; overflow-y: auto; margin-bottom: 0.75rem; }
    .comment-item { padding: 0.5rem 0; border-bottom: 1px solid var(--ps-border); }
    .comment-date { font-size: 0.75rem; color: var(--ps-text-muted); margin-left: 0.5rem; }
    .attachment-row {
      display: flex; justify-content: space-between; align-items: center;
      padding: 0.45rem 0; border-bottom: 1px solid var(--ps-border);
    }
    .kanban-board {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(230px, 1fr));
      gap: 1rem;
      align-items: start;
    }
    .kanban-col {
      background: #f8fafc;
      border: 1px solid var(--ps-border);
      border-radius: 10px;
      padding: 0.75rem;
      display: flex;
      flex-direction: column;
      gap: 0.65rem;
    }
    .kanban-col {
      background: #f8fafc;
      border: 1px solid var(--ps-border);
      border-radius: 10px;
      padding: 0.75rem;
      min-height: 220px;
      display: flex;
      flex-direction: column;
      gap: 0.65rem;
      transition: background-color 0.15s ease, border-color 0.15s ease;
      &.drag-over {
        background: var(--ps-primary-soft);
        border-color: var(--ps-primary);
      }
    }
    .kanban-col-header {
      display: flex; justify-content: space-between; align-items: center;
      font-weight: 700; font-size: 0.8rem; color: var(--ps-text-muted);
    }
    .col-count {
      background: #e2e8f0; color: var(--ps-text); border-radius: 999px;
      padding: 0.1rem 0.5rem; font-size: 0.75rem;
    }
    .kanban-card {
      background: #fff; border: 1px solid var(--ps-border); border-radius: 8px;
      padding: 0.75rem; box-shadow: var(--ps-shadow);
      display: flex; flex-direction: column; gap: 0.45rem;
      cursor: grab;
      &:active { cursor: grabbing; }
      &.dragging { opacity: 0.5; }
    }
    .kanban-card-top { display: flex; justify-content: space-between; align-items: center; gap: 0.4rem; }
    .kanban-title { font-weight: 600; cursor: pointer; color: var(--ps-primary); }
    .kanban-meta { font-size: 0.78rem; color: var(--ps-text-muted); }
    .kanban-actions { display: flex; justify-content: space-between; align-items: center; gap: 0.4rem; margin-top: 0.25rem; }
    .kanban-empty { text-align: center; color: var(--ps-text-muted); font-size: 0.82rem; padding: 1rem 0; }
  `],
})
export class TasksComponent implements OnInit {
  private readonly api = inject(ApiService);
  private readonly auth = inject(AuthService);
  private readonly route = inject(ActivatedRoute);
  private readonly fb = inject(FormBuilder);
  private readonly toast = inject(ToastService);
  private readonly ws = inject(WebSocketService);

  constructor() {
    this.ws.taskEvents$.pipe(takeUntilDestroyed()).subscribe((ev) => {
      if (ev.type === 'TASK_COMMENT_ADDED') {
        const comment = ev.payload as TaskComment;
        if (this.activeTask()?.id === comment.task_id) {
          this.comments.update((list) =>
            list.some((c) => c.id === comment.id) ? list : [...list, comment]
          );
        }
        return;
      }
      if (ev.type === 'TASK_DELETED') {
        const deleted = ev.payload as { id: string };
        this.tasks.update((list) => list.filter((t) => t.id !== deleted.id));
        return;
      }
      const updated = ev.payload as Task;
      if (ev.type === 'TASK_CREATED') {
        this.load(this.page());
        return;
      }
      this.tasks.update((list) => list.map((t) => (t.id === updated.id ? updated : t)));
    });
  }

  myOnly = false;
  readonly tasks = signal<Task[]>([]);
  readonly projects = signal<Project[]>([]);
  readonly orgUsers = signal<UserProfile[]>([]);
  readonly activeTask = signal<Task | null>(null);
  readonly comments = signal<TaskComment[]>([]);
  readonly attachments = signal<TaskAttachment[]>([]);
  readonly loading = signal(true);
  readonly submitting = signal(false);
  readonly showCreateModal = signal(false);
  readonly editingTaskId = signal<string | null>(null);
  readonly viewMode = signal<'table' | 'board'>('table');
  readonly kanbanColumns: TaskStatus[] = ['TODO', 'IN_PROGRESS', 'IN_REVIEW', 'DONE'];
  readonly draggedTask = signal<Task | null>(null);
  readonly dragOverCol = signal<TaskStatus | null>(null);
  readonly page = signal(1);
  readonly totalPages = signal(1);
  readonly total = signal(0);

  search = '';
  statusFilter = '';
  priorityFilter = '';
  sortDir: 'desc' | 'asc' = 'desc';
  newComment = '';

  readonly form = this.fb.nonNullable.group({
    project_id: ['', Validators.required],
    title: ['', [Validators.required, Validators.minLength(2)]],
    description: [''],
    status: ['TODO'],
    priority: ['MEDIUM'],
    assignee_id: [''],
    due_date: [''],
  });

  canManage(): boolean {
    return this.auth.hasAnyRole(['ORG_ADMIN', 'PROJECT_MANAGER']);
  }

  ngOnInit(): void {
    this.myOnly = !!this.route.snapshot.data['myOnly'];
    this.load(1);
    const taskId = this.route.snapshot.queryParamMap.get('taskId');
    if (taskId) {
      this.api.getTask(taskId).subscribe({
        next: (res) => this.openDetail(res.data),
      });
    }
    if (this.canManage()) {
      this.api.getProjects({ page: 1, page_size: 100 }).subscribe({
        next: (res) => this.projects.set(res.data),
      });
      this.api.getUsers({ page: 1, page_size: 100 }).subscribe({
        next: (res) => this.orgUsers.set(res.data),
      });
    }
  }

  load(p: number): void {
    this.loading.set(true);
    this.api
      .getTasks(
        { page: p, page_size: 10, search: this.search, status: this.statusFilter, priority: this.priorityFilter, sort_dir: this.sortDir },
        this.myOnly
      )
      .subscribe({
        next: (res) => {
          this.tasks.set(res.data);
          this.page.set(res.meta.page);
          this.totalPages.set(res.meta.total_pages);
          this.total.set(res.meta.total);
          this.loading.set(false);
        },
        error: () => this.loading.set(false),
      });
  }

  tasksByStatus(status: TaskStatus): Task[] {
    return this.tasks().filter((t) => t.status === status);
  }

  onDragStart(event: DragEvent, task: Task): void {
    this.draggedTask.set(task);
    if (event.dataTransfer) {
      event.dataTransfer.effectAllowed = 'move';
      event.dataTransfer.setData('text/plain', task.id);
    }
  }

  onDragEnd(): void {
    this.draggedTask.set(null);
    this.dragOverCol.set(null);
  }

  onDragOver(event: DragEvent, status: TaskStatus): void {
    event.preventDefault();
    if (event.dataTransfer) {
      event.dataTransfer.dropEffect = 'move';
    }
    this.dragOverCol.set(status);
  }

  onDragLeave(status: TaskStatus): void {
    if (this.dragOverCol() === status) {
      this.dragOverCol.set(null);
    }
  }

  onDrop(event: DragEvent, targetStatus: TaskStatus): void {
    event.preventDefault();
    const task = this.draggedTask();
    this.draggedTask.set(null);
    this.dragOverCol.set(null);
    if (task && task.status !== targetStatus) {
      this.changeStatus(task, targetStatus);
    }
  }

  exportCsv(): void {
    exportToCsv(
      'projectsphere-tasks.csv',
      ['Title', 'Project', 'Assignee', 'Priority', 'Status', 'Due Date'],
      this.tasks().map((t) => [
        t.title,
        t.project_name || '',
        t.assignee_name || 'Unassigned',
        t.priority,
        t.status,
        t.due_date ? t.due_date.slice(0, 10) : '',
      ])
    );
  }

  openNewTask(): void {
    this.editingTaskId.set(null);
    this.form.controls.project_id.setValidators([Validators.required]);
    this.form.reset({ project_id: '', title: '', description: '', status: 'TODO', priority: 'MEDIUM', assignee_id: '', due_date: '' });
    this.form.controls.project_id.updateValueAndValidity();
    this.showCreateModal.set(true);
  }

  openEditTask(t: Task): void {
    this.editingTaskId.set(t.id);
    this.form.controls.project_id.clearValidators();
    this.form.patchValue({
      project_id: t.project_id,
      title: t.title,
      description: t.description || '',
      status: t.status,
      priority: t.priority,
      assignee_id: t.assignee_id || '',
      due_date: t.due_date ? t.due_date.slice(0, 10) : '',
    });
    this.form.controls.project_id.updateValueAndValidity();
    this.showCreateModal.set(true);
  }

  saveTask(): void {
    const valid = validateFormWithToast(
      this.form,
      { project_id: 'Project', title: 'Task Title', priority: 'Priority' },
      this.toast
    );
    if (!valid) return;
    this.submitting.set(true);
    const v = this.form.getRawValue();
    const editId = this.editingTaskId();
    const payload: Record<string, unknown> = {
      title: v.title,
      description: v.description,
      status: v.status,
      priority: v.priority,
      assignee_id: v.assignee_id || null,
      due_date: v.due_date ? new Date(v.due_date).toISOString() : null,
    };
    const obs = editId ? this.api.updateTask(editId, payload) : this.api.createTask(v.project_id, payload);
    obs.subscribe({
      next: () => {
        this.submitting.set(false);
        this.toast.success(editId ? 'Task updated.' : 'Task created.');
        this.showCreateModal.set(false);
        this.load(editId ? this.page() : 1);
      },
      error: (err) => {
        this.submitting.set(false);
        this.toast.error(err.error?.error?.message || 'Failed to save task');
      },
    });
  }

  changeStatus(t: Task, status: TaskStatus): void {
    this.api.updateTaskStatus(t.id, status).subscribe({
      next: (res) => {
        this.toast.success('Task status updated.');
        this.tasks.update((list) => list.map((item) => (item.id === t.id ? res.data : item)));
      },
      error: () => this.load(this.page()),
    });
  }

  deleteTask(t: Task): void {
    if (!confirm(`Delete task "${t.title}"?`)) return;
    this.api.deleteTask(t.id).subscribe({
      next: () => {
        this.toast.success('Task deleted.');
        this.load(this.page());
      },
    });
  }

  openDetail(t: Task): void {
    this.activeTask.set(t);
    this.api.getComments(t.id).subscribe({ next: (res) => this.comments.set(res.data) });
    this.api.getAttachments(t.id).subscribe({ next: (res) => this.attachments.set(res.data) });
  }

  postComment(): void {
    const t = this.activeTask();
    if (!t || !this.newComment.trim()) return;
    this.api.addComment(t.id, this.newComment).subscribe({
      next: (res) => {
        this.comments.update((list) => (list.some((c) => c.id === res.data.id) ? list : [...list, res.data]));
        this.newComment = '';
        this.toast.success('Comment posted.');
      },
    });
  }

  onFileSelected(event: Event): void {
    const t = this.activeTask();
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0];
    if (!t || !file) return;
    this.api.uploadAttachment(t.id, file).subscribe({
      next: (res) => {
        this.attachments.update((list) => [res.data, ...list]);
        this.toast.success('File uploaded.');
        input.value = '';
      },
      error: (err) => this.toast.error(err.error?.error?.message || 'Upload failed'),
    });
  }

  downloadAttachment(a: TaskAttachment): void {
    this.api.downloadAttachment(a.id).subscribe({
      next: (blob) => {
        const url = URL.createObjectURL(blob);
        const link = document.createElement('a');
        link.href = url;
        link.download = a.original_name;
        link.click();
        URL.revokeObjectURL(url);
      },
    });
  }

  deleteAttachment(a: TaskAttachment): void {
    this.api.deleteAttachment(a.id).subscribe({
      next: () => {
        this.attachments.update((list) => list.filter((x) => x.id !== a.id));
        this.toast.success('Attachment deleted.');
      },
    });
  }
}
