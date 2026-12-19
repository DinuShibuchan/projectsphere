import { Component, EventEmitter, Input, Output } from '@angular/core';

@Component({
  selector: 'app-pagination',
  standalone: true,
  template: `
    @if (totalPages > 1) {
      <div class="pagination-bar">
        <span class="meta-text">Page {{ page }} of {{ totalPages }} ({{ total }} items)</span>
        <div class="actions">
          <button class="btn btn-secondary btn-sm" [disabled]="page <= 1" (click)="pageChange.emit(page - 1)">Previous</button>
          <button class="btn btn-secondary btn-sm" [disabled]="page >= totalPages" (click)="pageChange.emit(page + 1)">Next</button>
        </div>
      </div>
    }
  `,
  styles: [`
    .pagination-bar {
      display: flex;
      justify-content: space-between;
      align-items: center;
      margin-top: 1rem;
      padding-top: 0.75rem;
      border-top: 1px solid var(--ps-border);
    }
    .meta-text { color: var(--ps-text-muted); font-size: 0.85rem; }
    .actions { display: flex; gap: 0.5rem; }
  `],
})
export class PaginationComponent {
  @Input() page = 1;
  @Input() totalPages = 1;
  @Input() total = 0;
  @Output() pageChange = new EventEmitter<number>();
}
