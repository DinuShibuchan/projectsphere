package service

import (
	"context"
	"strings"

	"github.com/beinex/projectsphere/backend/ent"
	"github.com/beinex/projectsphere/backend/ent/auditlog"
	"github.com/beinex/projectsphere/backend/ent/tenant"
	"github.com/beinex/projectsphere/backend/ent/user"
	"github.com/beinex/projectsphere/backend/internal/config"
	"github.com/beinex/projectsphere/backend/internal/database"
	"github.com/beinex/projectsphere/backend/internal/domain"
	"github.com/beinex/projectsphere/backend/internal/dto"
	"github.com/beinex/projectsphere/backend/internal/util"
	"github.com/google/uuid"
)

type AdminService struct {
	client *ent.Client
	cfg    *config.Config
}

func NewAdminService(client *ent.Client, cfg *config.Config) *AdminService {
	return &AdminService{client: client, cfg: cfg}
}

func (s *AdminService) GetDashboard(ctx context.Context) (*dto.AdminDashboardResponse, error) {
	total, err := s.client.Tenant.Query().Count(ctx)
	if err != nil {
		return nil, err
	}
	active, err := s.client.Tenant.Query().Where(tenant.StatusEQ(tenant.StatusACTIVE)).Count(ctx)
	if err != nil {
		return nil, err
	}
	suspended, err := s.client.Tenant.Query().Where(tenant.StatusEQ(tenant.StatusSUSPENDED)).Count(ctx)
	if err != nil {
		return nil, err
	}
	usersCount, err := s.client.User.Query().Where(user.RoleNEQ(user.RoleSUPER_ADMIN)).Count(ctx)
	if err != nil {
		return nil, err
	}

	return &dto.AdminDashboardResponse{
		TotalTenants:     int64(total),
		ActiveTenants:    int64(active),
		SuspendedTenants: int64(suspended),
		TotalUsers:       int64(usersCount),
	}, nil
}

func (s *AdminService) ListTenants(ctx context.Context, q util.ListQuery, statusFilter string) ([]dto.TenantResponse, int, error) {
	query := s.client.Tenant.Query()
	if q.Search != "" {
		query = query.Where(
			tenant.Or(
				tenant.NameContainsFold(q.Search),
				tenant.SlugContainsFold(q.Search),
				tenant.ContactEmailContainsFold(q.Search),
			),
		)
	}
	if statusFilter == "ACTIVE" || statusFilter == "SUSPENDED" {
		query = query.Where(tenant.StatusEQ(tenant.Status(statusFilter)))
	}

	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	if q.SortDir == "asc" {
		query = query.Order(ent.Asc(tenant.FieldCreatedAt))
	} else {
		query = query.Order(ent.Desc(tenant.FieldCreatedAt))
	}

	rows, err := query.
		Offset((q.Page - 1) * q.PageSize).
		Limit(q.PageSize).
		WithUsers().
		All(ctx)
	if err != nil {
		return nil, 0, err
	}

	result := make([]dto.TenantResponse, 0, len(rows))
	for _, t := range rows {
		result = append(result, dto.TenantResponse{
			ID:           t.ID,
			Name:         t.Name,
			Slug:         t.Slug,
			ContactEmail: t.ContactEmail,
			ContactPhone: t.ContactPhone,
			Status:       string(t.Status),
			UserCount:    len(t.Edges.Users),
			CreatedAt:    t.CreatedAt,
			UpdatedAt:    t.UpdatedAt,
		})
	}
	return result, total, nil
}

// CreateTenantWithAdmin atomically creates a tenant organization and its initial ORG_ADMIN user.
func (s *AdminService) CreateTenantWithAdmin(ctx context.Context, actorID uuid.UUID, req dto.CreateTenantRequest) (*dto.TenantResponse, error) {
	if err := util.ValidatePasswordStrength(req.AdminPassword); err != nil {
		return nil, err
	}
	slug := strings.ToLower(strings.TrimSpace(req.Slug))
	adminEmail := strings.ToLower(strings.TrimSpace(req.AdminEmail))

	slugExists, err := s.client.Tenant.Query().Where(tenant.SlugEqualFold(slug)).Exist(ctx)
	if err != nil {
		return nil, err
	}
	if slugExists {
		return nil, domain.NewConflictError("Organization slug is already taken")
	}

	emailExists, err := s.client.User.Query().Where(user.EmailEqualFold(adminEmail)).Exist(ctx)
	if err != nil {
		return nil, err
	}
	if emailExists {
		return nil, domain.NewConflictError("Admin email is already registered")
	}

	pwHash, err := util.HashPassword(req.AdminPassword)
	if err != nil {
		return nil, err
	}

	var createdTenant *ent.Tenant
	err = database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		t, err := tx.Tenant.Create().
			SetName(strings.TrimSpace(req.Name)).
			SetSlug(slug).
			SetContactEmail(strings.ToLower(strings.TrimSpace(req.ContactEmail))).
			SetContactPhone(strings.TrimSpace(req.ContactPhone)).
			SetStatus(tenant.StatusACTIVE).
			Save(ctx)
		if err != nil {
			return err
		}

		adminUser, err := tx.User.Create().
			SetTenantID(t.ID).
			SetFullName(strings.TrimSpace(req.AdminName)).
			SetEmail(adminEmail).
			SetPasswordHash(pwHash).
			SetRole(user.RoleORG_ADMIN).
			SetIsActive(true).
			Save(ctx)
		if err != nil {
			return err
		}

		if err := RecordAuditTx(ctx, tx, nil, &actorID, "TENANT_CREATED", "TENANT", &t.ID, map[string]any{
			"slug":            t.Slug,
			"org_admin_id":    adminUser.ID.String(),
			"org_admin_email": adminUser.Email,
		}); err != nil {
			return err
		}

		createdTenant = t
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &dto.TenantResponse{
		ID:           createdTenant.ID,
		Name:         createdTenant.Name,
		Slug:         createdTenant.Slug,
		ContactEmail: createdTenant.ContactEmail,
		ContactPhone: createdTenant.ContactPhone,
		Status:       string(createdTenant.Status),
		UserCount:    1,
		CreatedAt:    createdTenant.CreatedAt,
		UpdatedAt:    createdTenant.UpdatedAt,
	}, nil
}

func (s *AdminService) UpdateTenantStatus(ctx context.Context, actorID, tenantID uuid.UUID, req dto.UpdateTenantStatusRequest) (*dto.TenantResponse, error) {
	t, err := s.client.Tenant.Get(ctx, tenantID)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, domain.NewNotFoundError("Organization not found")
		}
		return nil, err
	}

	updated, err := t.Update().
		SetStatus(tenant.Status(req.Status)).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	_ = RecordAudit(ctx, s.client, nil, &actorID, "TENANT_STATUS_UPDATED", "TENANT", &updated.ID, map[string]any{
		"status": string(updated.Status),
	})

	return &dto.TenantResponse{
		ID:           updated.ID,
		Name:         updated.Name,
		Slug:         updated.Slug,
		ContactEmail: updated.ContactEmail,
		ContactPhone: updated.ContactPhone,
		Status:       string(updated.Status),
		CreatedAt:    updated.CreatedAt,
		UpdatedAt:    updated.UpdatedAt,
	}, nil
}

func (s *AdminService) ListPlatformActivity(ctx context.Context, q util.ListQuery) ([]dto.AuditLogResponse, int, error) {
	query := s.client.AuditLog.Query().Where(auditlog.TenantIDIsNil())
	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	logs, err := query.
		Order(ent.Desc(auditlog.FieldCreatedAt)).
		Offset((q.Page - 1) * q.PageSize).
		Limit(q.PageSize).
		WithActor().
		All(ctx)
	if err != nil {
		return nil, 0, err
	}

	res := make([]dto.AuditLogResponse, 0, len(logs))
	for _, l := range logs {
		var actorName string
		if l.Edges.Actor != nil {
			actorName = l.Edges.Actor.FullName
		}
		res = append(res, dto.AuditLogResponse{
			ID:         l.ID,
			TenantID:   l.TenantID,
			ActorID:    l.ActorID,
			ActorName:  actorName,
			Action:     l.Action,
			EntityType: l.EntityType,
			EntityID:   l.EntityID,
			Metadata:   l.Metadata,
			CreatedAt:  l.CreatedAt,
		})
	}
	return res, total, nil
}

func (s *AdminService) GetSettings() dto.PlatformSettingsResponse {
	return dto.PlatformSettingsResponse{
		PlatformName:   "ProjectSphere",
		MaxUploadMB:    s.cfg.MaxUploadBytes / (1024 * 1024),
		JWTExpiryHours: s.cfg.JWTExpiryHours,
		TenantSignup:   "SUPER_ADMIN_ONLY",
	}
}
