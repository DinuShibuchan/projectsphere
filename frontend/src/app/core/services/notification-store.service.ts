import { Injectable, inject, signal } from '@angular/core';
import { ApiService } from './api.service';

@Injectable({ providedIn: 'root' })
export class NotificationStoreService {
  private readonly api = inject(ApiService);
  readonly unreadCount = signal(0);

  refresh(): void {
    this.api.getNotifications(1, 50).subscribe({
      next: (res) => {
        const unread = res.data.filter((n) => !n.is_read).length;
        this.unreadCount.set(unread);
      },
    });
  }

  decrement(): void {
    this.unreadCount.update((c) => Math.max(0, c - 1));
  }

  clearAll(): void {
    this.unreadCount.set(0);
  }
}
