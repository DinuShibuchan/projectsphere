import { DatePipe } from '@angular/common';
import { Component, OnInit, inject, signal } from '@angular/core';
import { AuditLogItem } from '../../core/models/api.models';
import { ApiService } from '../../core/services/api.service';

@Component({
  selector: 'app-admin-activity',
  standalone: true,
  imports: [DatePipe],
  template: `
    <div class="page-header">
      <div>
        <h1>Platform Activity</h1>
        <p>Platform-level tenant lifecycle and admin audit events</p>
      </div>
    </div>
    <div class="card">
      @if (loading()) {
        <div class="state-box">Loading activity...</div>
      } @else if (logs().length === 0) {
        <div class="state-box">No platform activity recorded yet.</div>
      } @else {
        <div class="table-wrapper">
          <table class="data-table">
            <thead>
              <tr><th>Action</th><th>Entity</th><th>Actor</th><th>Timestamp</th></tr>
            </thead>
            <tbody>
              @for (l of logs(); track l.id) {
                <tr>
                  <td><strong>{{ l.action }}</strong></td>
                  <td>{{ l.entity_type }}</td>
                  <td>{{ l.actor_name || 'System' }}</td>
                  <td>{{ l.created_at | date:'medium' }}</td>
                </tr>
              }
            </tbody>
          </table>
        </div>
      }
    </div>
  `,
})
export class AdminActivityComponent implements OnInit {
  private readonly api = inject(ApiService);
  readonly loading = signal(true);
  readonly logs = signal<AuditLogItem[]>([]);

  ngOnInit(): void {
    this.api.getAdminActivity().subscribe({
      next: (res) => {
        this.logs.set(res.data);
        this.loading.set(false);
      },
      error: () => this.loading.set(false),
    });
  }
}
