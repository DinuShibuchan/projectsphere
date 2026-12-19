import { DatePipe } from '@angular/common';
import { Component, OnInit, inject, signal } from '@angular/core';
import { Router } from '@angular/router';
import { NotificationItem } from '../../core/models/api.models';
import { ApiService } from '../../core/services/api.service';
import { NotificationStoreService } from '../../core/services/notification-store.service';
import { ToastService } from '../../core/services/toast.service';

@Component({
  selector: 'app-notifications',
  standalone: true,
  imports: [DatePipe],
  template: `
    <div class="page-header">
      <div>
        <h1>Notifications</h1>
        <p>Task assignments, comments, and workspace alerts</p>
      </div>
      <button class="btn btn-secondary" (click)="markAllRead()">Mark All Read</button>
    </div>

    <div class="card">
      @if (loading()) {
        <div class="state-box">Loading notifications...</div>
      } @else if (items().length === 0) {
        <div class="state-box">You are all caught up!</div>
      } @else {
        @for (n of items(); track n.id) {
          <div class="notif-row" [class.unread]="!n.is_read">
            <div [class.clickable]="!!n.entity_id" (click)="openNotification(n)">
              <strong>{{ n.title }}</strong>
              <div>{{ n.message }}</div>
              <small style="color:var(--ps-text-muted)">{{ n.created_at | date:'medium' }}</small>
            </div>
            @if (!n.is_read) {
              <button class="btn btn-secondary btn-sm" (click)="markRead(n)">Mark Read</button>
            }
          </div>
        }
      }
    </div>
  `,
  styles: [`
    .notif-row {
      display: flex; justify-content: space-between; align-items: center;
      padding: 0.85rem; border-bottom: 1px solid var(--ps-border); border-radius: 6px;
      &.unread { background: var(--ps-primary-soft); }
    }
    .clickable { cursor: pointer; &:hover strong { color: var(--ps-primary); text-decoration: underline; } }
  `],
})
export class NotificationsComponent implements OnInit {
  private readonly api = inject(ApiService);
  private readonly router = inject(Router);
  private readonly notifStore = inject(NotificationStoreService);
  private readonly toast = inject(ToastService);
  readonly loading = signal(true);
  readonly items = signal<NotificationItem[]>([]);

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    this.api.getNotifications().subscribe({
      next: (res) => {
        this.items.set(res.data);
        this.notifStore.unreadCount.set(res.data.filter((n) => !n.is_read).length);
        this.loading.set(false);
      },
      error: () => this.loading.set(false),
    });
  }

  openNotification(n: NotificationItem): void {
    if (!n.entity_id) return;
    if (!n.is_read) {
      this.markRead(n);
    }
    void this.router.navigate(['/tasks'], { queryParams: { taskId: n.entity_id } });
  }

  markRead(n: NotificationItem): void {
    this.api.markNotificationRead(n.id).subscribe({
      next: () => {
        this.items.update((list) => list.map((x) => (x.id === n.id ? { ...x, is_read: true } : x)));
        this.notifStore.decrement();
      },
    });
  }

  markAllRead(): void {
    this.api.markAllNotificationsRead().subscribe({
      next: () => {
        this.items.update((list) => list.map((x) => ({ ...x, is_read: true })));
        this.notifStore.clearAll();
        this.toast.success('All notifications marked as read.');
      },
    });
  }
}
