export type UserRole = 'SUPER_ADMIN' | 'ORG_ADMIN' | 'PROJECT_MANAGER' | 'TEAM_MEMBER';
export type TenantStatus = 'ACTIVE' | 'SUSPENDED';
export type ProjectStatus = 'PLANNING' | 'ACTIVE' | 'ON_HOLD' | 'COMPLETED' | 'ARCHIVED';
export type TaskStatus = 'TODO' | 'IN_PROGRESS' | 'IN_REVIEW' | 'DONE';
export type Priority = 'LOW' | 'MEDIUM' | 'HIGH' | 'CRITICAL';

export interface ApiEnvelope<T> {
  data: T;
}

export interface PageMeta {
  page: number;
  page_size: number;
  total: number;
  total_pages: number;
}

export interface PaginatedEnvelope<T> {
  data: T[];
  meta: PageMeta;
}

export interface UserProfile {
  id: string;
  tenant_id?: string;
  tenant_name?: string;
  full_name: string;
  email: string;
  role: UserRole;
  is_active: boolean;
  created_at: string;
}

export interface LoginResponse {
  token: string;
  user: UserProfile;
}

export interface Tenant {
  id: string;
  name: string;
  slug: string;
  contact_email: string;
  contact_phone: string;
  status: TenantStatus;
  user_count?: number;
  created_at: string;
  updated_at: string;
}

export interface AdminDashboard {
  total_tenants: number;
  active_tenants: number;
  suspended_tenants: number;
  total_users: number;
}

export interface PlatformSettings {
  platform_name: string;
  max_upload_mb: number;
  jwt_expiry_hours: number;
  tenant_signup_mode: string;
}

export interface Project {
  id: string;
  tenant_id: string;
  name: string;
  description: string;
  status: ProjectStatus;
  priority: Priority;
  start_date?: string;
  end_date?: string;
  manager_id?: string;
  manager_name?: string;
  task_count: number;
  member_count: number;
  created_at: string;
  updated_at: string;
}

export interface ProjectMember {
  id: string;
  user_id: string;
  full_name: string;
  email: string;
  org_role: UserRole;
  role: 'MANAGER' | 'MEMBER';
  joined_at: string;
}

export interface Task {
  id: string;
  tenant_id: string;
  project_id: string;
  project_name?: string;
  title: string;
  description: string;
  status: TaskStatus;
  priority: Priority;
  due_date?: string;
  assignee_id?: string;
  assignee_name?: string;
  created_by_id: string;
  created_at: string;
  updated_at: string;
}

export interface TaskComment {
  id: string;
  task_id: string;
  author_id: string;
  author_name: string;
  body: string;
  created_at: string;
}

export interface TaskAttachment {
  id: string;
  task_id: string;
  uploaded_by_id: string;
  uploaded_by: string;
  original_name: string;
  mime_type: string;
  size_bytes: number;
  created_at: string;
}

export interface NotificationItem {
  id: string;
  title: string;
  message: string;
  type: string;
  is_read: boolean;
  entity_id?: string;
  created_at: string;
}

export interface AuditLogItem {
  id: string;
  tenant_id?: string;
  actor_id?: string;
  actor_name?: string;
  action: string;
  entity_type: string;
  entity_id?: string;
  metadata?: Record<string, unknown>;
  created_at: string;
}

export interface TenantDashboard {
  total_projects: number;
  active_projects: number;
  total_tasks: number;
  overdue_tasks: number;
  tasks_by_status: Record<string, number>;
  recent_activity: AuditLogItem[];
}
