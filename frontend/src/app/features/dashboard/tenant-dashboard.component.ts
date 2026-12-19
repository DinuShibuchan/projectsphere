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
          <h3>Tasks by Status</h3>
          <table class="data-table">
            <tbody>
              <tr><td>To Do</td><td><strong>{{ data()!.tasks_by_status['TODO'] || 0 }}</strong></td></tr>
              <tr><td>In Progress</td><td><strong>{{ data()!.tasks_by_status['IN_PROGRESS'] || 0 }}</strong></td></tr>
              <tr><td>In Review</td><td><strong>{{ data()!.tasks_by_status['IN_REVIEW'] || 0 }}</strong></td></tr>
              <tr><td>Done</td><td><strong>{{ data()!.tasks_by_status['DONE'] || 0 }}</strong></td></tr>
            </tbody>
          </table>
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
  `],
})
export class TenantDashboardComponent implements OnInit {
  private readonly api = inject(ApiService);
  readonly loading = signal(true);
  readonly data = signal<TenantDashboard | null>(null);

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
