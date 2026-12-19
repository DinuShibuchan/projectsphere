package dto

import (
	"time"

	"github.com/google/uuid"
)

// --- Auth ---

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type UserProfile struct {
	ID         uuid.UUID  `json:"id"`
	TenantID   *uuid.UUID `json:"tenant_id,omitempty"`
	TenantName string     `json:"tenant_name,omitempty"`
	FullName   string     `json:"full_name"`
	Email      string     `json:"email"`
	Role       string     `json:"role"`
	IsActive   bool       `json:"is_active"`
	CreatedAt  time.Time  `json:"created_at"`
}

type LoginResponse struct {
	Token string      `json:"token"`
	User  UserProfile `json:"user"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=8,max=72"`
}

// --- Super Admin / Tenants ---

type CreateTenantRequest struct {
	Name          string `json:"name" binding:"required,min=2,max=120"`
	Slug          string `json:"slug" binding:"required,min=2,max=80,alphanum"`
	ContactEmail  string `json:"contact_email" binding:"required,email"`
	ContactPhone  string `json:"contact_phone" binding:"max=40"`
	AdminName     string `json:"admin_name" binding:"required,min=2,max=120"`
	AdminEmail    string `json:"admin_email" binding:"required,email"`
	AdminPassword string `json:"admin_password" binding:"required,min=8,max=72"`
}

type UpdateTenantStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=ACTIVE SUSPENDED"`
}

type TenantResponse struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Slug         string    `json:"slug"`
	ContactEmail string    `json:"contact_email"`
	ContactPhone string    `json:"contact_phone"`
	Status       string    `json:"status"`
	UserCount    int       `json:"user_count,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type AdminDashboardResponse struct {
	TotalTenants     int64 `json:"total_tenants"`
	ActiveTenants    int64 `json:"active_tenants"`
	SuspendedTenants int64 `json:"suspended_tenants"`
	TotalUsers       int64 `json:"total_users"`
}

type PlatformSettingsResponse struct {
	PlatformName   string `json:"platform_name"`
	MaxUploadMB    int64  `json:"max_upload_mb"`
	JWTExpiryHours int    `json:"jwt_expiry_hours"`
	TenantSignup   string `json:"tenant_signup_mode"`
}

// --- Organization & Users ---

type UpdateOrganizationRequest struct {
	Name         string `json:"name" binding:"required,min=2,max=120"`
	ContactEmail string `json:"contact_email" binding:"required,email"`
	ContactPhone string `json:"contact_phone" binding:"max=40"`
}

type CreateUserRequest struct {
	FullName string `json:"full_name" binding:"required,min=2,max=120"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8,max=72"`
	Role     string `json:"role" binding:"required,oneof=ORG_ADMIN PROJECT_MANAGER TEAM_MEMBER"`
}

type UpdateUserRequest struct {
	FullName string `json:"full_name" binding:"required,min=2,max=120"`
	Role     string `json:"role" binding:"required,oneof=ORG_ADMIN PROJECT_MANAGER TEAM_MEMBER"`
}

type UpdateUserStatusRequest struct {
	IsActive bool `json:"is_active"`
}

// --- Projects ---

type CreateProjectRequest struct {
	Name        string      `json:"name" binding:"required,min=2,max=160"`
	Description string      `json:"description"`
	Status      string      `json:"status" binding:"omitempty,oneof=PLANNING ACTIVE ON_HOLD COMPLETED ARCHIVED"`
	Priority    string      `json:"priority" binding:"omitempty,oneof=LOW MEDIUM HIGH CRITICAL"`
	StartDate   *time.Time  `json:"start_date"`
	EndDate     *time.Time  `json:"end_date"`
	ManagerID   *uuid.UUID  `json:"manager_id"`
	MemberIDs   []uuid.UUID `json:"member_ids"`
}

type UpdateProjectRequest struct {
	Name        string     `json:"name" binding:"required,min=2,max=160"`
	Description string     `json:"description"`
	Status      string     `json:"status" binding:"required,oneof=PLANNING ACTIVE ON_HOLD COMPLETED ARCHIVED"`
	Priority    string     `json:"priority" binding:"required,oneof=LOW MEDIUM HIGH CRITICAL"`
	StartDate   *time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
	ManagerID   *uuid.UUID `json:"manager_id"`
}

type AddProjectMemberRequest struct {
	UserID uuid.UUID `json:"user_id" binding:"required"`
	Role   string    `json:"role" binding:"required,oneof=MANAGER MEMBER"`
}

type ProjectMemberResponse struct {
	ID       uuid.UUID `json:"id"`
	UserID   uuid.UUID `json:"user_id"`
	FullName string    `json:"full_name"`
	Email    string    `json:"email"`
	OrgRole  string    `json:"org_role"`
	Role     string    `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
}

type ProjectResponse struct {
	ID          uuid.UUID  `json:"id"`
	TenantID    uuid.UUID  `json:"tenant_id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	StartDate   *time.Time `json:"start_date,omitempty"`
	EndDate     *time.Time `json:"end_date,omitempty"`
	ManagerID   *uuid.UUID `json:"manager_id,omitempty"`
	ManagerName string     `json:"manager_name,omitempty"`
	TaskCount   int        `json:"task_count"`
	MemberCount int        `json:"member_count"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// --- Tasks ---

type CreateTaskRequest struct {
	Title       string     `json:"title" binding:"required,min=2,max=200"`
	Description string     `json:"description"`
	Status      string     `json:"status" binding:"omitempty,oneof=TODO IN_PROGRESS IN_REVIEW DONE"`
	Priority    string     `json:"priority" binding:"omitempty,oneof=LOW MEDIUM HIGH CRITICAL"`
	DueDate     *time.Time `json:"due_date"`
	AssigneeID  *uuid.UUID `json:"assignee_id"`
}

type UpdateTaskRequest struct {
	Title       string     `json:"title" binding:"required,min=2,max=200"`
	Description string     `json:"description"`
	Status      string     `json:"status" binding:"required,oneof=TODO IN_PROGRESS IN_REVIEW DONE"`
	Priority    string     `json:"priority" binding:"required,oneof=LOW MEDIUM HIGH CRITICAL"`
	DueDate     *time.Time `json:"due_date"`
	AssigneeID  *uuid.UUID `json:"assignee_id"`
}

type UpdateTaskStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=TODO IN_PROGRESS IN_REVIEW DONE"`
}

type TaskResponse struct {
	ID           uuid.UUID  `json:"id"`
	TenantID     uuid.UUID  `json:"tenant_id"`
	ProjectID    uuid.UUID  `json:"project_id"`
	ProjectName  string     `json:"project_name,omitempty"`
	Title        string     `json:"title"`
	Description  string     `json:"description"`
	Status       string     `json:"status"`
	Priority     string     `json:"priority"`
	DueDate      *time.Time `json:"due_date,omitempty"`
	AssigneeID   *uuid.UUID `json:"assignee_id,omitempty"`
	AssigneeName string     `json:"assignee_name,omitempty"`
	CreatedByID  uuid.UUID  `json:"created_by_id"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// --- Comments & Attachments ---

type CreateCommentRequest struct {
	Body string `json:"body" binding:"required,min=1,max=2000"`
}

type CommentResponse struct {
	ID         uuid.UUID `json:"id"`
	TaskID     uuid.UUID `json:"task_id"`
	AuthorID   uuid.UUID `json:"author_id"`
	AuthorName string    `json:"author_name"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"created_at"`
}

type AttachmentResponse struct {
	ID           uuid.UUID `json:"id"`
	TaskID       uuid.UUID `json:"task_id"`
	UploadedByID uuid.UUID `json:"uploaded_by_id"`
	UploadedBy   string    `json:"uploaded_by"`
	OriginalName string    `json:"original_name"`
	MimeType     string    `json:"mime_type"`
	SizeBytes    int64     `json:"size_bytes"`
	CreatedAt    time.Time `json:"created_at"`
}

// --- Notifications & Audit Logs & Dashboard ---

type NotificationResponse struct {
	ID        uuid.UUID  `json:"id"`
	Title     string     `json:"title"`
	Message   string     `json:"message"`
	Type      string     `json:"type"`
	IsRead    bool       `json:"is_read"`
	EntityID  *uuid.UUID `json:"entity_id,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

type AuditLogResponse struct {
	ID         uuid.UUID      `json:"id"`
	TenantID   *uuid.UUID     `json:"tenant_id,omitempty"`
	ActorID    *uuid.UUID     `json:"actor_id,omitempty"`
	ActorName  string         `json:"actor_name,omitempty"`
	Action     string         `json:"action"`
	EntityType string         `json:"entity_type"`
	EntityID   *uuid.UUID     `json:"entity_id,omitempty"`
	Metadata   map[string]any `json:"metadata,omitempty"`
	CreatedAt  time.Time      `json:"created_at"`
}

type TenantDashboardResponse struct {
	TotalProjects  int                `json:"total_projects"`
	ActiveProjects int                `json:"active_projects"`
	TotalTasks     int                `json:"total_tasks"`
	OverdueTasks   int                `json:"overdue_tasks"`
	TasksByStatus  map[string]int     `json:"tasks_by_status"`
	RecentActivity []AuditLogResponse `json:"recent_activity"`
}
