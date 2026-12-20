import { Component, OnDestroy, OnInit, inject, signal } from '@angular/core';
import { RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { AuthService } from '../services/auth.service';
import { NotificationStoreService } from '../services/notification-store.service';
import { WebSocketService } from '../services/websocket.service';

@Component({
  selector: 'app-shell',
  standalone: true,
  imports: [RouterOutlet, RouterLink, RouterLinkActive],
  template: `
    <div class="shell" [class.drawer-open]="mobileMenuOpen()">
      <aside class="sidebar">
        <div class="brand">
          <span class="brand-logo">PS</span>
          <div>
            <div class="brand-name">ProjectSphere</div>
            <div class="brand-sub">{{ auth.user()?.tenant_name || 'Platform Admin' }}</div>
          </div>
        </div>

        <nav class="nav-list" (click)="mobileMenuOpen.set(false)">
          @if (auth.isSuperAdmin()) {
            <a routerLink="/admin/dashboard" routerLinkActive="active">Platform Dashboard</a>
            <a routerLink="/admin/tenants" routerLinkActive="active">Organizations</a>
            <a routerLink="/admin/activity" routerLinkActive="active">Platform Activity</a>
            <a routerLink="/admin/settings" routerLinkActive="active">Platform Settings</a>
          } @else {
            <a routerLink="/dashboard" routerLinkActive="active">Dashboard</a>
            <a routerLink="/projects" routerLinkActive="active">Projects</a>
            <a routerLink="/tasks" routerLinkActive="active" [routerLinkActiveOptions]="{ exact: true }">All Tasks</a>
            <a routerLink="/tasks/my" routerLinkActive="active">My Tasks</a>
            <a routerLink="/notifications" routerLinkActive="active" class="nav-notif">
              <span>Notifications</span>
              @if (notifStore.unreadCount() > 0) {
                <span class="unread-pill">{{ notifStore.unreadCount() }}</span>
              }
            </a>
            @if (auth.hasAnyRole(['ORG_ADMIN', 'PROJECT_MANAGER'])) {
              <a routerLink="/audit-logs" routerLinkActive="active">Audit Logs</a>
            }
            @if (auth.hasAnyRole(['ORG_ADMIN'])) {
              <a routerLink="/organization" routerLinkActive="active">Organization & Users</a>
            }
          }
          <a routerLink="/profile" routerLinkActive="active">My Profile</a>
        </nav>

        <div class="sidebar-footer">
          <div class="user-info">
            <div class="user-name">{{ auth.user()?.full_name }}</div>
            <div class="user-role">{{ auth.user()?.role }}</div>
          </div>
          <button class="btn btn-secondary btn-sm" (click)="signOut()">Sign Out</button>
        </div>
      </aside>

      <div class="main-area">
        <header class="topbar">
          <button class="menu-toggle btn btn-secondary btn-sm" (click)="mobileMenuOpen.set(!mobileMenuOpen())">
            Menu
          </button>
          <div class="topbar-right" style="display:flex; align-items:center; gap:0.5rem;">
            @if (!auth.isSuperAdmin()) {
              <span class="ws-pill" [class]="'ws-' + ws.status()">
                <span class="ws-dot"></span>
                {{ ws.status() === 'connected' ? 'Live' : ws.status() === 'connecting' ? 'Connecting...' : 'Offline' }}
              </span>
            }
            <span class="role-pill">{{ auth.user()?.role }}</span>
          </div>
        </header>
        <main class="content">
          <router-outlet />
        </main>
      </div>
    </div>
  `,
  styles: [`
    .shell { display: flex; min-height: 100vh; }
    .sidebar {
      width: 250px;
      background: #0f172a;
      color: #f8fafc;
      display: flex;
      flex-direction: column;
      padding: 1.25rem 1rem;
      flex-shrink: 0;
    }
    .brand { display: flex; align-items: center; gap: 0.75rem; margin-bottom: 1.5rem; padding: 0 0.25rem; }
    .brand-logo {
      width: 36px; height: 36px; border-radius: 8px;
      background: var(--ps-primary); color: #fff;
      display: grid; place-items: center; font-weight: 800;
    }
    .brand-name { font-weight: 700; font-size: 1rem; }
    .brand-sub { font-size: 0.75rem; color: #94a3b8; }
    .nav-list { display: flex; flex-direction: column; gap: 0.25rem; flex: 1; }
    .nav-list a {
      color: #cbd5e1; padding: 0.6rem 0.75rem; border-radius: 8px; font-weight: 500;
      display: flex; align-items: center; justify-content: space-between;
      &:hover { background: rgba(255,255,255,0.08); color: #fff; }
      &.active { background: var(--ps-primary); color: #fff; font-weight: 600; }
    }
    .unread-pill {
      background: #ef4444; color: #fff; font-size: 0.7rem; font-weight: 700;
      padding: 0.1rem 0.45rem; border-radius: 999px;
    }
    .sidebar-footer {
      border-top: 1px solid rgba(255,255,255,0.12);
      padding-top: 1rem; display: flex; flex-direction: column; gap: 0.6rem;
    }
    .user-name { font-weight: 600; font-size: 0.88rem; }
    .user-role { font-size: 0.75rem; color: #94a3b8; }
    .main-area { flex: 1; display: flex; flex-direction: column; min-width: 0; }
    .topbar {
      height: 54px; background: #fff; border-bottom: 1px solid var(--ps-border);
      display: flex; align-items: center; justify-content: space-between; padding: 0 1.5rem;
    }
    .menu-toggle { display: none; }
    .role-pill {
      font-size: 0.75rem; font-weight: 700; padding: 0.25rem 0.65rem;
      border-radius: 999px; background: var(--ps-primary-soft); color: var(--ps-primary);
    }
    .ws-pill {
      display: inline-flex; align-items: center; gap: 0.35rem;
      font-size: 0.72rem; font-weight: 700; padding: 0.22rem 0.6rem; border-radius: 999px;
      &.ws-connected { background: var(--ps-success-bg); color: var(--ps-success); }
      &.ws-connecting { background: var(--ps-warning-bg); color: var(--ps-warning); }
      &.ws-disconnected { background: #f1f5f9; color: #64748b; }
    }
    .ws-dot { width: 7px; height: 7px; border-radius: 50%; background: currentColor; }
    .content { padding: 1.5rem; flex: 1; }
    @media (max-width: 860px) {
      .sidebar { position: fixed; inset: 0 auto 0 0; z-index: 900; transform: translateX(-100%); transition: transform 0.2s ease; }
      .shell.drawer-open .sidebar { transform: translateX(0); }
      .menu-toggle { display: inline-flex; }
    }
  `],
})
export class ShellComponent implements OnInit, OnDestroy {
  readonly auth = inject(AuthService);
  readonly notifStore = inject(NotificationStoreService);
  readonly ws = inject(WebSocketService);
  readonly mobileMenuOpen = signal(false);

  ngOnInit(): void {
    if (!this.auth.isSuperAdmin()) {
      this.notifStore.refresh();
      this.ws.connect();
    }
  }

  ngOnDestroy(): void {
    this.ws.disconnect();
  }

  signOut(): void {
    this.ws.disconnect();
    this.auth.logout();
  }
}
