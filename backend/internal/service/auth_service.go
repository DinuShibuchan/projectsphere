package service

import (
	"context"
	"strings"

	"github.com/beinex/projectsphere/backend/ent"
	"github.com/beinex/projectsphere/backend/ent/tenant"
	"github.com/beinex/projectsphere/backend/ent/user"
	"github.com/beinex/projectsphere/backend/internal/config"
	"github.com/beinex/projectsphere/backend/internal/domain"
	"github.com/beinex/projectsphere/backend/internal/dto"
	"github.com/beinex/projectsphere/backend/internal/util"
	"github.com/google/uuid"
)

type AuthService struct {
	client *ent.Client
	cfg    *config.Config
}

func NewAuthService(client *ent.Client, cfg *config.Config) *AuthService {
	return &AuthService{client: client, cfg: cfg}
}

func (s *AuthService) Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	u, err := s.client.User.Query().
		Where(user.EmailEqualFold(email)).
		WithTenant().
		Only(ctx)
	if err != nil {
		return nil, domain.NewUnauthorizedError("Invalid email or password")
	}

	if !util.VerifyPassword(req.Password, u.PasswordHash) {
		return nil, domain.NewUnauthorizedError("Invalid email or password")
	}

	if !u.IsActive {
		return nil, domain.NewInactiveError("Your user account has been deactivated")
	}

	var tenantName string
	if u.Role != user.RoleSUPER_ADMIN {
		if u.Edges.Tenant == nil || u.Edges.Tenant.Status != tenant.StatusACTIVE {
			return nil, domain.NewInactiveError("Your organization workspace is currently suspended")
		}
		tenantName = u.Edges.Tenant.Name
	}

	token, err := util.GenerateToken(u.ID, u.TenantID, string(u.Role), s.cfg.JWTSecret, s.cfg.JWTExpiryHours)
	if err != nil {
		return nil, err
	}

	_ = RecordAudit(ctx, s.client, u.TenantID, &u.ID, "USER_LOGIN", "USER", &u.ID, map[string]any{
		"role": string(u.Role),
	})

	return &dto.LoginResponse{
		Token: token,
		User: dto.UserProfile{
			ID:         u.ID,
			TenantID:   u.TenantID,
			TenantName: tenantName,
			FullName:   u.FullName,
			Email:      u.Email,
			Role:       string(u.Role),
			IsActive:   u.IsActive,
			CreatedAt:  u.CreatedAt,
		},
	}, nil
}

func (s *AuthService) GetMe(ctx context.Context, userID uuid.UUID) (*dto.UserProfile, error) {
	u, err := s.client.User.Query().
		Where(user.IDEQ(userID)).
		WithTenant().
		Only(ctx)
	if err != nil {
		return nil, domain.NewNotFoundError("User not found")
	}

	var tenantName string
	if u.Edges.Tenant != nil {
		tenantName = u.Edges.Tenant.Name
	}

	return &dto.UserProfile{
		ID:         u.ID,
		TenantID:   u.TenantID,
		TenantName: tenantName,
		FullName:   u.FullName,
		Email:      u.Email,
		Role:       string(u.Role),
		IsActive:   u.IsActive,
		CreatedAt:  u.CreatedAt,
	}, nil
}

func (s *AuthService) ChangePassword(ctx context.Context, userID uuid.UUID, req dto.ChangePasswordRequest) error {
	if err := util.ValidatePasswordStrength(req.NewPassword); err != nil {
		return err
	}
	u, err := s.client.User.Get(ctx, userID)
	if err != nil {
		return domain.NewNotFoundError("User not found")
	}
	if !util.VerifyPassword(req.CurrentPassword, u.PasswordHash) {
		return domain.NewUnauthorizedError("Current password is incorrect")
	}
	newHash, err := util.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}
	if _, err := u.Update().SetPasswordHash(newHash).Save(ctx); err != nil {
		return err
	}
	_ = RecordAudit(ctx, s.client, u.TenantID, &u.ID, "USER_PASSWORD_CHANGED", "USER", &u.ID, nil)
	return nil
}
