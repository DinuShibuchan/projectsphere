import { Component, Input } from '@angular/core';

@Component({
  selector: 'app-status-badge',
  standalone: true,
  template: `<span class="badge" [class]="'badge ' + badgeClass">{{ label || value }}</span>`,
  styles: [`
    .badge {
      display: inline-block;
      padding: 0.2rem 0.6rem;
      border-radius: 999px;
      font-size: 0.72rem;
      font-weight: 700;
      letter-spacing: 0.02em;
      text-transform: uppercase;
    }
    .success { background: var(--ps-success-bg); color: var(--ps-success); }
    .warning { background: var(--ps-warning-bg); color: var(--ps-warning); }
    .danger  { background: var(--ps-danger-bg); color: var(--ps-danger); }
    .info    { background: var(--ps-info-bg); color: var(--ps-info); }
    .neutral { background: #f1f5f9; color: #475569; }
  `],
})
export class StatusBadgeComponent {
  @Input({ required: true }) value = '';
  @Input() label = '';

  get badgeClass(): string {
    switch (this.value) {
      case 'ACTIVE':
      case 'DONE':
      case 'COMPLETED':
        return 'success';
      case 'IN_PROGRESS':
      case 'IN_REVIEW':
      case 'HIGH':
        return 'info';
      case 'PLANNING':
      case 'ON_HOLD':
      case 'MEDIUM':
        return 'warning';
      case 'SUSPENDED':
      case 'CRITICAL':
      case 'INACTIVE':
        return 'danger';
      default:
        return 'neutral';
    }
  }
}
