import { Injectable, inject, signal } from '@angular/core';
import { Subject } from 'rxjs';
import { environment } from '../../../environments/environment';
import { ApiService } from './api.service';
import { AuthService } from './auth.service';
import { NotificationStoreService } from './notification-store.service';
import { ToastService } from './toast.service';

export interface WsEvent<T = unknown> {
  type:
    | 'TASK_CREATED'
    | 'TASK_UPDATED'
    | 'TASK_STATUS_UPDATED'
    | 'TASK_DELETED'
    | 'TASK_COMMENT_ADDED'
    | 'NOTIFICATION_CREATED'
    | 'PRESENCE_UPDATED'
    | 'PONG';
  tenant_id: string;
  payload: T;
}

export type WsStatus = 'connected' | 'connecting' | 'disconnected';

@Injectable({ providedIn: 'root' })
export class WebSocketService {
  private readonly api = inject(ApiService);
  private readonly auth = inject(AuthService);
  private readonly notifStore = inject(NotificationStoreService);
  private readonly toast = inject(ToastService);

  private socket: WebSocket | null = null;
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
  private manualClose = false;
  private retryDelayMs = 2000;

  readonly status = signal<WsStatus>('disconnected');
  readonly onlineUserIds = signal<Set<string>>(new Set());
  readonly taskEvents$ = new Subject<WsEvent>();

  isOnline(userId: string): boolean {
    return this.onlineUserIds().has(userId);
  }

  connect(): void {
    const token = this.auth.token();
    if (!token || this.auth.isSuperAdmin()) {
      return;
    }
    if (this.socket && (this.socket.readyState === WebSocket.OPEN || this.socket.readyState === WebSocket.CONNECTING)) {
      return;
    }

    this.manualClose = false;
    this.status.set('connecting');

    const url = this.buildWsUrl(token);
    this.socket = new WebSocket(url);

    this.socket.onopen = () => {
      this.status.set('connected');
      this.retryDelayMs = 2000;
      this.api.getPresence().subscribe({
        next: (res) => this.onlineUserIds.set(new Set(res.data.online_user_ids || [])),
      });
    };

    this.socket.onmessage = (event: MessageEvent<string>) => {
      try {
        const msg = JSON.parse(event.data) as WsEvent;
        if (msg.type === 'NOTIFICATION_CREATED') {
          this.notifStore.unreadCount.update((c) => c + 1);
          const p = msg.payload as { title?: string; message?: string };
          this.toast.info(p?.message || p?.title || 'New notification received');
        } else if (msg.type === 'PRESENCE_UPDATED') {
          const p = msg.payload as { online_user_ids?: string[] };
          this.onlineUserIds.set(new Set(p?.online_user_ids || []));
        } else if (msg.type.startsWith('TASK_')) {
          this.taskEvents$.next(msg);
        }
      } catch {
        // Ignore malformed frames
      }
    };

    this.socket.onclose = () => {
      this.socket = null;
      this.status.set('disconnected');
      if (!this.manualClose && this.auth.isAuthenticated() && !this.auth.isSuperAdmin()) {
        this.scheduleReconnect();
      }
    };

    this.socket.onerror = () => {
      this.socket?.close();
    };
  }

  disconnect(): void {
    this.manualClose = true;
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
    if (this.socket) {
      this.socket.close();
      this.socket = null;
    }
    this.status.set('disconnected');
  }

  private scheduleReconnect(): void {
    if (this.reconnectTimer) return;
    const delay = this.retryDelayMs;
    this.retryDelayMs = Math.min(this.retryDelayMs * 2, 15000);
    this.reconnectTimer = setTimeout(() => {
      this.reconnectTimer = null;
      this.connect();
    }, delay);
  }

  private buildWsUrl(token: string): string {
    const base = environment.apiUrl;
    if (base.startsWith('http://') || base.startsWith('https://')) {
      const wsBase = base.replace(/^http/, 'ws');
      return `${wsBase}/ws?token=${encodeURIComponent(token)}`;
    }
    const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    return `${proto}//${window.location.host}${base}/ws?token=${encodeURIComponent(token)}`;
  }
}
