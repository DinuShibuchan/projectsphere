package service

import (
	"context"
	"strings"

	"github.com/beinex/projectsphere/backend/ent"
	"github.com/beinex/projectsphere/backend/ent/project"
	"github.com/beinex/projectsphere/backend/ent/projectmember"
	"github.com/beinex/projectsphere/backend/ent/user"
	"github.com/beinex/projectsphere/backend/internal/database"
	"github.com/beinex/projectsphere/backend/internal/domain"
	"github.com/beinex/projectsphere/backend/internal/dto"
	"github.com/beinex/projectsphere/backend/internal/util"
	"github.com/google/uuid"
)

type ProjectService struct {
	client *ent.Client
}

func NewProjectService(client *ent.Client) *ProjectService {
	return &ProjectService{client: client}
}

func (s *ProjectService) ListProjects(ctx context.Context, tenantID, userID uuid.UUID, role string, q util.ListQuery, statusFilter string) ([]dto.ProjectResponse, int, error) {
	query := s.client.Project.Query().Where(project.TenantIDEQ(tenantID))

	// TEAM_MEMBER sees only projects they belong to or manage.
	if role == string(user.RoleTEAM_MEMBER) {
		query = query.Where(
			project.Or(
				project.ManagerIDEQ(userID),
				project.HasMembersWith(projectmember.UserIDEQ(userID)),
			),
		)
	}

	if q.Search != "" {
		query = query.Where(
			project.Or(
				project.NameContainsFold(q.Search),
				project.DescriptionContainsFold(q.Search),
			),
		)
	}
	if statusFilter != "" {
		query = query.Where(project.StatusEQ(project.Status(statusFilter)))
	}

	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	if q.SortDir == "asc" {
		query = query.Order(ent.Asc(project.FieldCreatedAt))
	} else {
		query = query.Order(ent.Desc(project.FieldCreatedAt))
	}

	rows, err := query.
		Offset((q.Page - 1) * q.PageSize).
		Limit(q.PageSize).
		WithManager().
		WithMembers().
		WithTasks().
		All(ctx)
	if err != nil {
		return nil, 0, err
	}

	res := make([]dto.ProjectResponse, 0, len(rows))
	for _, p := range rows {
		res = append(res, toProjectResponse(p))
	}
	return res, total, nil
}

// CreateProject atomically creates a project, adds its manager & initial members, and records an audit log.
func (s *ProjectService) CreateProject(ctx context.Context, tenantID, actorID uuid.UUID, req dto.CreateProjectRequest) (*dto.ProjectResponse, error) {
	if req.StartDate != nil && req.EndDate != nil && req.EndDate.Before(*req.StartDate) {
		return nil, domain.NewValidationError("End date cannot be earlier than start date")
	}

	if req.ManagerID != nil {
		exists, err := s.client.User.Query().
			Where(user.IDEQ(*req.ManagerID), user.TenantIDEQ(tenantID), user.IsActiveEQ(true)).
			Exist(ctx)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, domain.NewValidationError("Selected project manager does not belong to your organization")
		}
	}

	status := project.StatusPLANNING
	if req.Status != "" {
		status = project.Status(req.Status)
	}
	priority := project.PriorityMEDIUM
	if req.Priority != "" {
		priority = project.Priority(req.Priority)
	}

	var createdID uuid.UUID
	err := database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		builder := tx.Project.Create().
			SetTenantID(tenantID).
			SetName(strings.TrimSpace(req.Name)).
			SetDescription(strings.TrimSpace(req.Description)).
			SetStatus(status).
			SetPriority(priority)

		if req.StartDate != nil {
			builder.SetStartDate(*req.StartDate)
		}
		if req.EndDate != nil {
			builder.SetEndDate(*req.EndDate)
		}
		if req.ManagerID != nil {
			builder.SetManagerID(*req.ManagerID)
		}

		p, err := builder.Save(ctx)
		if err != nil {
			return err
		}
		createdID = p.ID

		memberSet := make(map[uuid.UUID]struct{})
		if req.ManagerID != nil {
			memberSet[*req.ManagerID] = struct{}{}
			if _, err := tx.ProjectMember.Create().
				SetProjectID(p.ID).
				SetUserID(*req.ManagerID).
				SetRole(projectmember.RoleMANAGER).
				Save(ctx); err != nil {
				return err
			}
		}

		for _, mid := range req.MemberIDs {
			if _, seen := memberSet[mid]; seen {
				continue
			}
			validUser, err := tx.User.Query().
				Where(user.IDEQ(mid), user.TenantIDEQ(tenantID), user.IsActiveEQ(true)).
				Exist(ctx)
			if err != nil {
				return err
			}
			if !validUser {
				return domain.NewValidationError("All project members must be active users in your organization")
			}
			memberSet[mid] = struct{}{}
			if _, err := tx.ProjectMember.Create().
				SetProjectID(p.ID).
				SetUserID(mid).
				SetRole(projectmember.RoleMEMBER).
				Save(ctx); err != nil {
				return err
			}
		}

		return RecordAuditTx(ctx, tx, &tenantID, &actorID, "PROJECT_CREATED", "PROJECT", &p.ID, map[string]any{
			"name": p.Name,
		})
	})
	if err != nil {
		return nil, err
	}

	return s.GetProject(ctx, tenantID, actorID, string(user.RoleORG_ADMIN), createdID)
}

func (s *ProjectService) GetProject(ctx context.Context, tenantID, userID uuid.UUID, role string, projectID uuid.UUID) (*dto.ProjectResponse, error) {
	query := s.client.Project.Query().
		Where(project.IDEQ(projectID), project.TenantIDEQ(tenantID))

	if role == string(user.RoleTEAM_MEMBER) {
		query = query.Where(
			project.Or(
				project.ManagerIDEQ(userID),
				project.HasMembersWith(projectmember.UserIDEQ(userID)),
			),
		)
	}

	p, err := query.WithManager().WithMembers().WithTasks().Only(ctx)
	if err != nil {
		return nil, domain.NewNotFoundError("Project not found")
	}

	resp := toProjectResponse(p)
	return &resp, nil
}

func (s *ProjectService) UpdateProject(ctx context.Context, tenantID, actorID, projectID uuid.UUID, req dto.UpdateProjectRequest) (*dto.ProjectResponse, error) {
	if req.StartDate != nil && req.EndDate != nil && req.EndDate.Before(*req.StartDate) {
		return nil, domain.NewValidationError("End date cannot be earlier than start date")
	}

	p, err := s.client.Project.Query().
		Where(project.IDEQ(projectID), project.TenantIDEQ(tenantID)).
		Only(ctx)
	if err != nil {
		return nil, domain.NewNotFoundError("Project not found")
	}

	updater := p.Update().
		SetName(strings.TrimSpace(req.Name)).
		SetDescription(strings.TrimSpace(req.Description)).
		SetStatus(project.Status(req.Status)).
		SetPriority(project.Priority(req.Priority))

	if req.StartDate != nil {
		updater.SetStartDate(*req.StartDate)
	} else {
		updater.ClearStartDate()
	}
	if req.EndDate != nil {
		updater.SetEndDate(*req.EndDate)
	} else {
		updater.ClearEndDate()
	}
	if req.ManagerID != nil {
		valid, err := s.client.User.Query().
			Where(user.IDEQ(*req.ManagerID), user.TenantIDEQ(tenantID), user.IsActiveEQ(true)).
			Exist(ctx)
		if err != nil {
			return nil, err
		}
		if !valid {
			return nil, domain.NewValidationError("Selected manager does not belong to your organization")
		}
		updater.SetManagerID(*req.ManagerID)
	} else {
		updater.ClearManagerID()
	}

	if _, err := updater.Save(ctx); err != nil {
		return nil, err
	}

	_ = RecordAudit(ctx, s.client, &tenantID, &actorID, "PROJECT_UPDATED", "PROJECT", &projectID, map[string]any{
		"name":   req.Name,
		"status": req.Status,
	})

	return s.GetProject(ctx, tenantID, actorID, string(user.RoleORG_ADMIN), projectID)
}

func (s *ProjectService) DeleteProject(ctx context.Context, tenantID, actorID, projectID uuid.UUID) error {
	p, err := s.client.Project.Query().
		Where(project.IDEQ(projectID), project.TenantIDEQ(tenantID)).
		Only(ctx)
	if err != nil {
		return domain.NewNotFoundError("Project not found")
	}

	return database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		if _, err := tx.ProjectMember.Delete().Where(projectmember.ProjectIDEQ(p.ID)).Exec(ctx); err != nil {
			return err
		}
		if err := tx.Project.DeleteOneID(p.ID).Exec(ctx); err != nil {
			return err
		}
		return RecordAuditTx(ctx, tx, &tenantID, &actorID, "PROJECT_DELETED", "PROJECT", &p.ID, map[string]any{
			"name": p.Name,
		})
	})
}

func (s *ProjectService) ListMembers(ctx context.Context, tenantID, projectID uuid.UUID) ([]dto.ProjectMemberResponse, error) {
	exists, err := s.client.Project.Query().
		Where(project.IDEQ(projectID), project.TenantIDEQ(tenantID)).
		Exist(ctx)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, domain.NewNotFoundError("Project not found")
	}

	members, err := s.client.ProjectMember.Query().
		Where(projectmember.ProjectIDEQ(projectID)).
		WithUser().
		All(ctx)
	if err != nil {
		return nil, err
	}

	res := make([]dto.ProjectMemberResponse, 0, len(members))
	for _, m := range members {
		if m.Edges.User == nil {
			continue
		}
		res = append(res, dto.ProjectMemberResponse{
			ID:       m.ID,
			UserID:   m.UserID,
			FullName: m.Edges.User.FullName,
			Email:    m.Edges.User.Email,
			OrgRole:  string(m.Edges.User.Role),
			Role:     string(m.Role),
			JoinedAt: m.JoinedAt,
		})
	}
	return res, nil
}

func (s *ProjectService) AddMember(ctx context.Context, tenantID, actorID, projectID uuid.UUID, req dto.AddProjectMemberRequest) (*dto.ProjectMemberResponse, error) {
	projExists, err := s.client.Project.Query().
		Where(project.IDEQ(projectID), project.TenantIDEQ(tenantID)).
		Exist(ctx)
	if err != nil {
		return nil, err
	}
	if !projExists {
		return nil, domain.NewNotFoundError("Project not found")
	}

	u, err := s.client.User.Query().
		Where(user.IDEQ(req.UserID), user.TenantIDEQ(tenantID), user.IsActiveEQ(true)).
		Only(ctx)
	if err != nil {
		return nil, domain.NewValidationError("User not found or inactive in your organization")
	}

	already, err := s.client.ProjectMember.Query().
		Where(projectmember.ProjectIDEQ(projectID), projectmember.UserIDEQ(req.UserID)).
		Exist(ctx)
	if err != nil {
		return nil, err
	}
	if already {
		return nil, domain.NewConflictError("User is already a member of this project")
	}

	pm, err := s.client.ProjectMember.Create().
		SetProjectID(projectID).
		SetUserID(req.UserID).
		SetRole(projectmember.Role(req.Role)).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	_ = RecordAudit(ctx, s.client, &tenantID, &actorID, "PROJECT_MEMBER_ADDED", "PROJECT", &projectID, map[string]any{
		"user_id": u.ID.String(),
		"role":    req.Role,
	})

	return &dto.ProjectMemberResponse{
		ID:       pm.ID,
		UserID:   u.ID,
		FullName: u.FullName,
		Email:    u.Email,
		OrgRole:  string(u.Role),
		Role:     string(pm.Role),
		JoinedAt: pm.JoinedAt,
	}, nil
}

func (s *ProjectService) RemoveMember(ctx context.Context, tenantID, actorID, projectID, userID uuid.UUID) error {
	projExists, err := s.client.Project.Query().
		Where(project.IDEQ(projectID), project.TenantIDEQ(tenantID)).
		Exist(ctx)
	if err != nil {
		return err
	}
	if !projExists {
		return domain.NewNotFoundError("Project not found")
	}

	deleted, err := s.client.ProjectMember.Delete().
		Where(projectmember.ProjectIDEQ(projectID), projectmember.UserIDEQ(userID)).
		Exec(ctx)
	if err != nil {
		return err
	}
	if deleted == 0 {
		return domain.NewNotFoundError("Project member not found")
	}

	_ = RecordAudit(ctx, s.client, &tenantID, &actorID, "PROJECT_MEMBER_REMOVED", "PROJECT", &projectID, map[string]any{
		"user_id": userID.String(),
	})
	return nil
}

func toProjectResponse(p *ent.Project) dto.ProjectResponse {
	var managerName string
	if p.Edges.Manager != nil {
		managerName = p.Edges.Manager.FullName
	}
	return dto.ProjectResponse{
		ID:          p.ID,
		TenantID:    p.TenantID,
		Name:        p.Name,
		Description: p.Description,
		Status:      string(p.Status),
		Priority:    string(p.Priority),
		StartDate:   p.StartDate,
		EndDate:     p.EndDate,
		ManagerID:   p.ManagerID,
		ManagerName: managerName,
		TaskCount:   len(p.Edges.Tasks),
		MemberCount: len(p.Edges.Members),
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}
