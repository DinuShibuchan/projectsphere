import { Routes } from '@angular/router';
import { authGuard, guestGuard, roleGuard } from './core/guards/auth.guard';
import { ShellComponent } from './core/layout/shell.component';

export const routes: Routes = [
  {
    path: 'login',
    canActivate: [guestGuard],
    loadComponent: () => import('./features/auth/login.component').then((m) => m.LoginComponent),
  },
  {
    path: '',
    component: ShellComponent,
    canActivate: [authGuard],
    children: [
      {
        path: 'admin/dashboard',
        canActivate: [roleGuard(['SUPER_ADMIN'])],
        loadComponent: () => import('./features/admin/admin-dashboard.component').then((m) => m.AdminDashboardComponent),
      },
      {
        path: 'admin/tenants',
        canActivate: [roleGuard(['SUPER_ADMIN'])],
        loadComponent: () => import('./features/admin/tenants.component').then((m) => m.TenantsComponent),
      },
      {
        path: 'admin/activity',
        canActivate: [roleGuard(['SUPER_ADMIN'])],
        loadComponent: () => import('./features/admin/admin-activity.component').then((m) => m.AdminActivityComponent),
      },
      {
        path: 'admin/settings',
        canActivate: [roleGuard(['SUPER_ADMIN'])],
        loadComponent: () => import('./features/admin/platform-settings.component').then((m) => m.PlatformSettingsComponent),
      },
      {
        path: 'dashboard',
        canActivate: [roleGuard(['ORG_ADMIN', 'PROJECT_MANAGER', 'TEAM_MEMBER'])],
        loadComponent: () => import('./features/dashboard/tenant-dashboard.component').then((m) => m.TenantDashboardComponent),
      },
      {
        path: 'organization',
        canActivate: [roleGuard(['ORG_ADMIN'])],
        loadComponent: () => import('./features/organization/organization.component').then((m) => m.OrganizationComponent),
      },
      {
        path: 'projects',
        canActivate: [roleGuard(['ORG_ADMIN', 'PROJECT_MANAGER', 'TEAM_MEMBER'])],
        loadComponent: () => import('./features/projects/projects.component').then((m) => m.ProjectsComponent),
      },
      {
        path: 'tasks',
        canActivate: [roleGuard(['ORG_ADMIN', 'PROJECT_MANAGER', 'TEAM_MEMBER'])],
        loadComponent: () => import('./features/tasks/tasks.component').then((m) => m.TasksComponent),
      },
      {
        path: 'tasks/my',
        data: { myOnly: true },
        canActivate: [roleGuard(['ORG_ADMIN', 'PROJECT_MANAGER', 'TEAM_MEMBER'])],
        loadComponent: () => import('./features/tasks/tasks.component').then((m) => m.TasksComponent),
      },
      {
        path: 'notifications',
        canActivate: [roleGuard(['ORG_ADMIN', 'PROJECT_MANAGER', 'TEAM_MEMBER'])],
        loadComponent: () => import('./features/activity/notifications.component').then((m) => m.NotificationsComponent),
      },
      {
        path: 'audit-logs',
        canActivate: [roleGuard(['ORG_ADMIN', 'PROJECT_MANAGER'])],
        loadComponent: () => import('./features/activity/audit-logs.component').then((m) => m.AuditLogsComponent),
      },
      {
        path: 'profile',
        loadComponent: () => import('./features/auth/profile.component').then((m) => m.ProfileComponent),
      },
      { path: '', pathMatch: 'full', redirectTo: 'dashboard' },
    ],
  },
  { path: '**', redirectTo: 'login' },
];
