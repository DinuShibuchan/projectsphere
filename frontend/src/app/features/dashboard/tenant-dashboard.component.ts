import { DatePipe } from '@angular/common';
import { Component, OnInit, inject, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { TenantDashboard } from '../../core/models/api.models';
import { ApiService } from '../../core/services/api.service';

@Component({
  selector: 'app-tenant-dashboard',
  standalone: true,
  imports: [RouterLink, DatePipe],
  template: `
    <div class="page-header">
      <div>
        <h1>Workspace Dashboard</h1>
        <p>Real-time project, task, and activity metrics for your organization</p>
      </div>
      <div style="display:flex; gap:0.5rem;">
        <a class="btn btn-secondary" routerLink="/tasks/my">My Tasks</a>
        <a class="btn btn-primary" routerLink="/projects">View Projects</a>
      </div>
    </div>

    @if (loading()) {
      <div class="card state-box">Loading dashboard...</div>
    } @else if (data()) {
      <div class="stats-grid">
        <div class="stat-card">
          <div class="stat-label">Total Projects</div>
          <div class="stat-value">{{ data()!.total_projects }}</div>
        </div>
        <div class="stat-card">
          <div class="stat-label">Active Projects</div>
          <div class="stat-value">{{ data()!.active_projects }}</div>
        </div>
        <div class="stat-card">
          <div class="stat-label">Total Tasks</div>
          <div class="stat-value">{{ data()!.total_tasks }}</div>
        </div>
        <a class="stat-card" routerLink="/tasks" style="color:inherit; display:block;">
          <div class="stat-label">Overdue Tasks</div>
          <div class="stat-value" style="color: var(--ps-danger)">{{ data()!.overdue_tasks }}</div>
        </a>
      </div>

      <div class="dashboard-cols">
        <div class="card">
          <h3>Tasks by Status ({{ completionPercent() }}% Complete)</h3>
          <div class="progress-track" style="margin-bottom: 1rem;">
            <div class="progress-fill success" [style.width.%]="completionPercent()"></div>
          </div>
          @for (row of statusRows(); track row.key) {
            <div class="bar-row">
              <div class="bar-label">
                <span>{{ row.label }}</span>
                <strong>{{ data()!.tasks_by_status[row.key] || 0 }}</strong>
              </div>
              <div class="progress-track">
                <div class="progress-fill" [class]="row.cls" [style.width.%]="statusPercent(row.key)"></div>
              </div>
            </div>
          }
        </div>

        <div class="card">
          <h3>Recent Activity</h3>
          @if (data()!.recent_activity.length === 0) {
            <div class="state-box">No recent activity yet.</div>
          } @else {
            <table class="data-table">
              <tbody>
                @for (a of data()!.recent_activity; track a.id) {
                  <tr>
                    <td><strong>{{ a.action }}</strong> ({{ a.entity_type }})</td>
                    <td>{{ a.actor_name || 'System' }}</td>
                    <td>{{ a.created_at | date:'short' }}</td>
                  </tr>
                }
              </tbody>
            </table>
          }
        </div>
      </div>
    }
  `,
  styles: [`
    .dashboard-cols {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(320px, 1fr));
      gap: 1rem;
    }
    h3 { margin-top: 0; font-size: 1.05rem; }
    .bar-row { margin-bottom: 0.75rem; }
    .bar-label { display: flex; justify-content: space-between; font-size: 0.84rem; margin-bottom: 0.25rem; }
    .progress-track {
      height: 8px; background: #e2e8f0; border-radius: 999px; overflow: hidden;
    }
    .progress-fill {
      height: 100%; border-radius: 999px; transition: width 0.3s ease;
      &.neutral { background: #64748b; }
      &.info    { background: var(--ps-primary); }
      &.warning { background: #d97706; }
      &.success { background: var(--ps-success); }
    }
  `],
})
export class TenantDashboardComponent implements OnInit {
  private readonly api = inject(ApiService);
  readonly loading = signal(true);
  readonly data = signal<TenantDashboard | null>(null);
  readonly statusRows = [
    { key: 'TODO', label: 'To Do', cls: 'neutral' },
    { key: 'IN_PROGRESS', label: 'In Progress', cls: 'info' },
    { key: 'IN_REVIEW', label: 'In Review', cls: 'warning' },
    { key: 'DONE', label: 'Done', cls: 'success' },
  ];

  completionPercent(): number {
    const d = this.data();
    if (!d || d.total_tasks === 0) return 0;
    return Math.round(((d.tasks_by_status['DONE'] || 0) / d.total_tasks) * 100);
  }

  statusPercent(key: string): number {
    const d = this.data();
    if (!d || d.total_tasks === 0) return 0;
    return Math.round(((d.tasks_by_status[key] || 0) / d.total_tasks) * 100);
  }

  ngOnInit(): void {
    this.api.getTenantDashboard().subscribe({
      next: (res) => {
        this.data.set(res.data);
        this.loading.set(false);
      },
      error: () => this.loading.set(false),
    });
  }
}
