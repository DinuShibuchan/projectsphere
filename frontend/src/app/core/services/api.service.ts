import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import {
  AdminDashboard,
  ApiEnvelope,
  AuditLogItem,
  NotificationItem,
  PaginatedEnvelope,
  PlatformSettings,
  Project,
  ProjectMember,
  Task,
  TaskAttachment,
  TaskComment,
  Tenant,
  TenantDashboard,
  UserProfile,
} from '../models/api.models';

@Injectable({ providedIn: 'root' })
export class ApiService {
  private readonly http = inject(HttpClient);
  private readonly base = environment.apiUrl;

  changePassword(currentPassword: string, newPassword: string): Observable<ApiEnvelope<{ message: string }>> {
    return this.http.patch<ApiEnvelope<{ message: string }>>(`${this.base}/auth/password`, {
      current_password: currentPassword,
      new_password: newPassword,
    });
  }

  // --- Platform Super Admin ---
  getAdminDashboard(): Observable<ApiEnvelope<AdminDashboard>> {
    return this.http.get<ApiEnvelope<AdminDashboard>>(`${this.base}/admin/dashboard`);
  }

  getTenants(params: Record<string, string | number>): Observable<PaginatedEnvelope<Tenant>> {
    return this.http.get<PaginatedEnvelope<Tenant>>(`${this.base}/admin/tenants`, {
      params: this.toParams(params),
    });
  }

  createTenant(payload: Record<string, string>): Observable<ApiEnvelope<Tenant>> {
    return this.http.post<ApiEnvelope<Tenant>>(`${this.base}/admin/tenants`, payload);
  }

  updateTenantStatus(id: string, status: 'ACTIVE' | 'SUSPENDED'): Observable<ApiEnvelope<Tenant>> {
    return this.http.patch<ApiEnvelope<Tenant>>(`${this.base}/admin/tenants/${id}/status`, { status });
  }

  getAdminActivity(page = 1, pageSize = 20): Observable<PaginatedEnvelope<AuditLogItem>> {
    return this.http.get<PaginatedEnvelope<AuditLogItem>>(`${this.base}/admin/activity`, {
      params: this.toParams({ page, page_size: pageSize }),
    });
  }

  getPlatformSettings(): Observable<ApiEnvelope<PlatformSettings>> {
    return this.http.get<ApiEnvelope<PlatformSettings>>(`${this.base}/admin/settings`);
  }

  // --- Tenant Dashboard ---
  getTenantDashboard(): Observable<ApiEnvelope<TenantDashboard>> {
    return this.http.get<ApiEnvelope<TenantDashboard>>(`${this.base}/dashboard`);
  }

  getPresence(): Observable<ApiEnvelope<{ online_user_ids: string[] }>> {
    return this.http.get<ApiEnvelope<{ online_user_ids: string[] }>>(`${this.base}/presence`);
  }

  // --- Organization & Users ---
  getOrganization(): Observable<ApiEnvelope<Tenant>> {
    return this.http.get<ApiEnvelope<Tenant>>(`${this.base}/organization`);
  }

  updateOrganization(payload: { name: string; contact_email: string; contact_phone: string }): Observable<ApiEnvelope<Tenant>> {
    return this.http.put<ApiEnvelope<Tenant>>(`${this.base}/organization`, payload);
  }

  getUsers(params: Record<string, string | number>): Observable<PaginatedEnvelope<UserProfile>> {
    return this.http.get<PaginatedEnvelope<UserProfile>>(`${this.base}/users`, {
      params: this.toParams(params),
    });
  }

  createUser(payload: Record<string, string>): Observable<ApiEnvelope<UserProfile>> {
    return this.http.post<ApiEnvelope<UserProfile>>(`${this.base}/users`, payload);
  }

  updateUser(id: string, payload: { full_name: string; role: string }): Observable<ApiEnvelope<UserProfile>> {
    return this.http.put<ApiEnvelope<UserProfile>>(`${this.base}/users/${id}`, payload);
  }

  updateUserStatus(id: string, isActive: boolean): Observable<ApiEnvelope<UserProfile>> {
    return this.http.patch<ApiEnvelope<UserProfile>>(`${this.base}/users/${id}/status`, { is_active: isActive });
  }

  // --- Projects ---
  getProjects(params: Record<string, string | number>): Observable<PaginatedEnvelope<Project>> {
    return this.http.get<PaginatedEnvelope<Project>>(`${this.base}/projects`, {
      params: this.toParams(params),
    });
  }

  getProject(id: string): Observable<ApiEnvelope<Project>> {
    return this.http.get<ApiEnvelope<Project>>(`${this.base}/projects/${id}`);
  }

  createProject(payload: Record<string, unknown>): Observable<ApiEnvelope<Project>> {
    return this.http.post<ApiEnvelope<Project>>(`${this.base}/projects`, payload);
  }

  updateProject(id: string, payload: Record<string, unknown>): Observable<ApiEnvelope<Project>> {
    return this.http.put<ApiEnvelope<Project>>(`${this.base}/projects/${id}`, payload);
  }

  deleteProject(id: string): Observable<ApiEnvelope<{ deleted: boolean }>> {
    return this.http.delete<ApiEnvelope<{ deleted: boolean }>>(`${this.base}/projects/${id}`);
  }

  getProjectMembers(projectId: string): Observable<ApiEnvelope<ProjectMember[]>> {
    return this.http.get<ApiEnvelope<ProjectMember[]>>(`${this.base}/projects/${projectId}/members`);
  }

  addProjectMember(projectId: string, userId: string, role: 'MANAGER' | 'MEMBER'): Observable<ApiEnvelope<ProjectMember>> {
    return this.http.post<ApiEnvelope<ProjectMember>>(`${this.base}/projects/${projectId}/members`, { user_id: userId, role });
  }

  removeProjectMember(projectId: string, userId: string): Observable<ApiEnvelope<{ removed: boolean }>> {
    return this.http.delete<ApiEnvelope<{ removed: boolean }>>(`${this.base}/projects/${projectId}/members/${userId}`);
  }

  // --- Tasks ---
  getTasks(params: Record<string, string | number>, myOnly = false): Observable<PaginatedEnvelope<Task>> {
    const endpoint = myOnly ? `${this.base}/tasks/my` : `${this.base}/tasks`;
    return this.http.get<PaginatedEnvelope<Task>>(endpoint, { params: this.toParams(params) });
  }

  getTask(id: string): Observable<ApiEnvelope<Task>> {
    return this.http.get<ApiEnvelope<Task>>(`${this.base}/tasks/${id}`);
  }

  createTask(projectId: string, payload: Record<string, unknown>): Observable<ApiEnvelope<Task>> {
    return this.http.post<ApiEnvelope<Task>>(`${this.base}/projects/${projectId}/tasks`, payload);
  }

  updateTask(id: string, payload: Record<string, unknown>): Observable<ApiEnvelope<Task>> {
    return this.http.put<ApiEnvelope<Task>>(`${this.base}/tasks/${id}`, payload);
  }

  updateTaskStatus(id: string, status: string): Observable<ApiEnvelope<Task>> {
    return this.http.patch<ApiEnvelope<Task>>(`${this.base}/tasks/${id}/status`, { status });
  }

  deleteTask(id: string): Observable<ApiEnvelope<{ deleted: boolean }>> {
    return this.http.delete<ApiEnvelope<{ deleted: boolean }>>(`${this.base}/tasks/${id}`);
  }

  // --- Comments & Attachments ---
  getComments(taskId: string): Observable<ApiEnvelope<TaskComment[]>> {
    return this.http.get<ApiEnvelope<TaskComment[]>>(`${this.base}/tasks/${taskId}/comments`);
  }

  addComment(taskId: string, body: string): Observable<ApiEnvelope<TaskComment>> {
    return this.http.post<ApiEnvelope<TaskComment>>(`${this.base}/tasks/${taskId}/comments`, { body });
  }

  getAttachments(taskId: string): Observable<ApiEnvelope<TaskAttachment[]>> {
    return this.http.get<ApiEnvelope<TaskAttachment[]>>(`${this.base}/tasks/${taskId}/attachments`);
  }

  uploadAttachment(taskId: string, file: File): Observable<ApiEnvelope<TaskAttachment>> {
    const form = new FormData();
    form.append('file', file);
    return this.http.post<ApiEnvelope<TaskAttachment>>(`${this.base}/tasks/${taskId}/attachments`, form);
  }

  downloadAttachment(attachmentId: string): Observable<Blob> {
    return this.http.get(`${this.base}/attachments/${attachmentId}/download`, { responseType: 'blob' });
  }

  deleteAttachment(attachmentId: string): Observable<ApiEnvelope<{ deleted: boolean }>> {
    return this.http.delete<ApiEnvelope<{ deleted: boolean }>>(`${this.base}/attachments/${attachmentId}`);
  }

  // --- Notifications & Audit ---
  getNotifications(page = 1, pageSize = 20): Observable<PaginatedEnvelope<NotificationItem>> {
    return this.http.get<PaginatedEnvelope<NotificationItem>>(`${this.base}/notifications`, {
      params: this.toParams({ page, page_size: pageSize }),
    });
  }

  markNotificationRead(id: string): Observable<ApiEnvelope<{ read: boolean }>> {
    return this.http.patch<ApiEnvelope<{ read: boolean }>>(`${this.base}/notifications/${id}/read`, {});
  }

  markAllNotificationsRead(): Observable<ApiEnvelope<{ read_all: boolean }>> {
    return this.http.patch<ApiEnvelope<{ read_all: boolean }>>(`${this.base}/notifications/read-all`, {});
  }

  getAuditLogs(params: Record<string, string | number>): Observable<PaginatedEnvelope<AuditLogItem>> {
    return this.http.get<PaginatedEnvelope<AuditLogItem>>(`${this.base}/audit-logs`, {
      params: this.toParams(params),
    });
  }

  private toParams(obj: Record<string, string | number>): HttpParams {
    let p = new HttpParams();
    for (const [k, v] of Object.entries(obj)) {
      if (v !== undefined && v !== null && v !== '') {
        p = p.set(k, String(v));
      }
    }
    return p;
  }
}
