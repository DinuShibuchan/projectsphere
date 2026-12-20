import { Component, OnInit, inject, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { AdminDashboard } from '../../core/models/api.models';
import { ApiService } from '../../core/services/api.service';

@Component({
  selector: 'app-admin-dashboard',
  standalone: true,
  imports: [RouterLink],
  template: `
    <div class="page-header">
      <div>
        <h1>Platform Overview</h1>
        <p>Monitor registered organizations and overall platform health</p>
      </div>
      <a class="btn btn-primary" routerLink="/admin/tenants">Manage Organizations</a>
    </div>

    @if (loading()) {
      <div class="card state-box">Loading platform statistics...</div>
    } @else if (error()) {
      <div class="card state-box error">{{ error() }}</div>
    } @else if (stats()) {
      <div class="stats-grid">
        <div class="stat-card">
          <div class="stat-label">Total Organizations</div>
          <div class="stat-value">{{ stats()!.total_tenants }}</div>
        </div>
        <div class="stat-card">
          <div class="stat-label">Active Organizations</div>
          <div class="stat-value">{{ stats()!.active_tenants }}</div>
        </div>
        <div class="stat-card">
          <div class="stat-label">Suspended Organizations</div>
          <div class="stat-value">{{ stats()!.suspended_tenants }}</div>
        </div>
        <div class="stat-card">
          <div class="stat-label">Total Tenant Users</div>
          <div class="stat-value">{{ stats()!.total_users }}</div>
        </div>
      </div>

      <div class="card">
        <h3>Platform Governance & Health ({{ activePercent() }}% Organizations Active)</h3>
        <div style="height: 8px; background: #e2e8f0; border-radius: 999px; overflow: hidden; margin-bottom: 1rem;">
          <div style="height: 100%; background: var(--ps-success); transition: width 0.3s ease;" [style.width.%]="activePercent()"></div>
        </div>
        <p>
          Super Admins manage tenant onboarding, activation/suspension, and platform-level configuration.
          Tenant business data (projects, tasks, comments, and attachments) remains strictly isolated per organization.
        </p>
      </div>
    }
  `,
})
export class AdminDashboardComponent implements OnInit {
  private readonly api = inject(ApiService);
  readonly loading = signal(true);
  readonly error = signal('');
  readonly stats = signal<AdminDashboard | null>(null);

  activePercent(): number {
    const s = this.stats();
    if (!s || s.total_tenants === 0) return 0;
    return Math.round((s.active_tenants / s.total_tenants) * 100);
  }

  ngOnInit(): void {
    this.api.getAdminDashboard().subscribe({
      next: (res) => {
        this.stats.set(res.data);
        this.loading.set(false);
      },
      error: () => {
        this.error.set('Failed to load platform dashboard');
        this.loading.set(false);
      },
    });
  }
}
