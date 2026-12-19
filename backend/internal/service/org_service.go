package service

import (
	"context"
	"strings"

	"github.com/beinex/projectsphere/backend/ent"
	"github.com/beinex/projectsphere/backend/ent/tenant"
	"github.com/beinex/projectsphere/backend/ent/user"
	"github.com/beinex/projectsphere/backend/internal/domain"
	"github.com/beinex/projectsphere/backend/internal/dto"
	"github.com/beinex/projectsphere/backend/internal/util"
	"github.com/google/uuid"
)

type OrgService struct {
	client *ent.Client
}

func NewOrgService(client *ent.Client) *OrgService {
	return &OrgService{client: client}
}

func (s *OrgService) GetOrganization(ctx context.Context, tenantID uuid.UUID) (*dto.TenantResponse, error) {
	t, err := s.client.Tenant.Query().
		Where(tenant.IDEQ(tenantID)).
		WithUsers().
		Only(ctx)
	if err != nil {
		return nil, domain.NewNotFoundError("Organization not found")
	}

	return &dto.TenantResponse{
		ID:           t.ID,
		Name:         t.Name,
		Slug:         t.Slug,
		ContactEmail: t.ContactEmail,
		ContactPhone: t.ContactPhone,
		Status:       string(t.Status),
		UserCount:    len(t.Edges.Users),
		CreatedAt:    t.CreatedAt,
		UpdatedAt:    t.UpdatedAt,
	}, nil
}

func (s *OrgService) UpdateOrganization(ctx context.Context, tenantID, actorID uuid.UUID, req dto.UpdateOrganizationRequest) (*dto.TenantResponse, error) {
	updated, err := s.client.Tenant.UpdateOneID(tenantID).
		SetName(strings.TrimSpace(req.Name)).
		SetContactEmail(strings.ToLower(strings.TrimSpace(req.ContactEmail))).
		SetContactPhone(strings.TrimSpace(req.ContactPhone)).
		Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, domain.NewNotFoundError("Organization not found")
		}
		return nil, err
	}

	_ = RecordAudit(ctx, s.client, &tenantID, &actorID, "ORGANIZATION_UPDATED", "TENANT", &tenantID, map[string]any{
		"name": updated.Name,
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

func (s *OrgService) ListUsers(ctx context.Context, tenantID uuid.UUID, q util.ListQuery, roleFilter string) ([]dto.UserProfile, int, error) {
	query := s.client.User.Query().Where(user.TenantIDEQ(tenantID))
	if q.Search != "" {
		query = query.Where(
			user.Or(
				user.FullNameContainsFold(q.Search),
				user.EmailContainsFold(q.Search),
			),
		)
	}
	if roleFilter != "" {
		query = query.Where(user.RoleEQ(user.Role(roleFilter)))
	}

	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	if q.SortDir == "asc" {
		query = query.Order(ent.Asc(user.FieldCreatedAt))
	} else {
		query = query.Order(ent.Desc(user.FieldCreatedAt))
	}

	rows, err := query.
		Offset((q.Page - 1) * q.PageSize).
		Limit(q.PageSize).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}

	res := make([]dto.UserProfile, 0, len(rows))
	for _, u := range rows {
		res = append(res, dto.UserProfile{
			ID:        u.ID,
			TenantID:  u.TenantID,
			FullName:  u.FullName,
			Email:     u.Email,
			Role:      string(u.Role),
			IsActive:  u.IsActive,
			CreatedAt: u.CreatedAt,
		})
	}
	return res, total, nil
}

func (s *OrgService) CreateUser(ctx context.Context, tenantID, actorID uuid.UUID, req dto.CreateUserRequest) (*dto.UserProfile, error) {
	if err := util.ValidatePasswordStrength(req.Password); err != nil {
		return nil, err
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	exists, err := s.client.User.Query().Where(user.EmailEqualFold(email)).Exist(ctx)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.NewConflictError("A user with this email already exists")
	}

	pwHash, err := util.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	u, err := s.client.User.Create().
		SetTenantID(tenantID).
		SetFullName(strings.TrimSpace(req.FullName)).
		SetEmail(email).
		SetPasswordHash(pwHash).
		SetRole(user.Role(req.Role)).
		SetIsActive(true).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	_ = RecordAudit(ctx, s.client, &tenantID, &actorID, "USER_CREATED", "USER", &u.ID, map[string]any{
		"email": u.Email,
		"role":  string(u.Role),
	})

	return &dto.UserProfile{
		ID:        u.ID,
		TenantID:  u.TenantID,
		FullName:  u.FullName,
		Email:     u.Email,
		Role:      string(u.Role),
		IsActive:  u.IsActive,
		CreatedAt: u.CreatedAt,
	}, nil
}

func (s *OrgService) UpdateUser(ctx context.Context, tenantID, actorID, targetUserID uuid.UUID, req dto.UpdateUserRequest) (*dto.UserProfile, error) {
	u, err := s.client.User.Query().
		Where(user.IDEQ(targetUserID), user.TenantIDEQ(tenantID)).
		Only(ctx)
	if err != nil {
		return nil, domain.NewNotFoundError("User not found in your organization")
	}

	updated, err := u.Update().
		SetFullName(strings.TrimSpace(req.FullName)).
		SetRole(user.Role(req.Role)).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	_ = RecordAudit(ctx, s.client, &tenantID, &actorID, "USER_UPDATED", "USER", &updated.ID, map[string]any{
		"role": string(updated.Role),
	})

	return &dto.UserProfile{
		ID:        updated.ID,
		TenantID:  updated.TenantID,
		FullName:  updated.FullName,
		Email:     updated.Email,
		Role:      string(updated.Role),
		IsActive:  updated.IsActive,
		CreatedAt: updated.CreatedAt,
	}, nil
}

func (s *OrgService) UpdateUserStatus(ctx context.Context, tenantID, actorID, targetUserID uuid.UUID, isActive bool) (*dto.UserProfile, error) {
	if actorID == targetUserID && !isActive {
		return nil, domain.NewValidationError("You cannot deactivate your own account")
	}

	u, err := s.client.User.Query().
		Where(user.IDEQ(targetUserID), user.TenantIDEQ(tenantID)).
		Only(ctx)
	if err != nil {
		return nil, domain.NewNotFoundError("User not found in your organization")
	}

	updated, err := u.Update().SetIsActive(isActive).Save(ctx)
	if err != nil {
		return nil, err
	}

	_ = RecordAudit(ctx, s.client, &tenantID, &actorID, "USER_STATUS_UPDATED", "USER", &updated.ID, map[string]any{
		"is_active": updated.IsActive,
	})

	return &dto.UserProfile{
		ID:        updated.ID,
		TenantID:  updated.TenantID,
		FullName:  updated.FullName,
		Email:     updated.Email,
		Role:      string(updated.Role),
		IsActive:  updated.IsActive,
		CreatedAt: updated.CreatedAt,
	}, nil
}
