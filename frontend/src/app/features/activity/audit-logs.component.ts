import { DatePipe } from '@angular/common';
import { Component, OnInit, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { AuditLogItem } from '../../core/models/api.models';
import { ApiService } from '../../core/services/api.service';
import { PaginationComponent } from '../../shared/components/pagination.component';
import { SearchInputComponent } from '../../shared/components/search-input.component';
import { exportToCsv } from '../../shared/utils/csv-export';

@Component({
  selector: 'app-audit-logs',
  standalone: true,
  imports: [DatePipe, FormsModule, PaginationComponent, SearchInputComponent],
  template: `
    <div class="page-header">
      <div>
        <h1>Audit Logs</h1>
        <p>Authorized activity history across your organization workspace</p>
      </div>
      <button class="btn btn-secondary" (click)="exportCsv()" [disabled]="logs().length === 0">Export CSV</button>
    </div>

    <div class="card">
      <div class="filters-bar">
        <app-search-input [(value)]="search" placeholder="Filter by action or entity..." (search)="load(1)" />
        @if (search) {
          <button class="btn btn-secondary" (click)="search = ''; load(1)">Remove Filter</button>
        }
      </div>

      @if (loading()) {
        <div class="state-box">Loading audit logs...</div>
      } @else if (logs().length === 0) {
        <div class="state-box">No audit records found.</div>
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
        <app-pagination [page]="page()" [totalPages]="totalPages()" [total]="total()" (pageChange)="load($event)" />
      }
    </div>
  `,
})
export class AuditLogsComponent implements OnInit {
  private readonly api = inject(ApiService);
  readonly loading = signal(true);
  readonly logs = signal<AuditLogItem[]>([]);
  readonly page = signal(1);
  readonly totalPages = signal(1);
  readonly total = signal(0);
  search = '';

  ngOnInit(): void {
    this.load(1);
  }

  load(p: number): void {
    this.loading.set(true);
    this.api.getAuditLogs({ page: p, page_size: 15, search: this.search }).subscribe({
      next: (res) => {
        this.logs.set(res.data);
        this.page.set(res.meta.page);
        this.totalPages.set(res.meta.total_pages);
        this.total.set(res.meta.total);
        this.loading.set(false);
      },
      error: () => this.loading.set(false),
    });
  }

  exportCsv(): void {
    exportToCsv(
      'projectsphere-audit-logs.csv',
      ['Action', 'Entity', 'Actor', 'Timestamp'],
      this.logs().map((l) => [l.action, l.entity_type, l.actor_name || 'System', l.created_at])
    );
  }
}
