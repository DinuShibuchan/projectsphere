package service

import (
	"context"
	"time"

	"github.com/beinex/projectsphere/backend/ent"
	"github.com/beinex/projectsphere/backend/ent/auditlog"
	"github.com/beinex/projectsphere/backend/ent/notification"
	"github.com/beinex/projectsphere/backend/ent/project"
	"github.com/beinex/projectsphere/backend/ent/projectmember"
	"github.com/beinex/projectsphere/backend/ent/task"
	"github.com/beinex/projectsphere/backend/ent/user"
	"github.com/beinex/projectsphere/backend/internal/domain"
	"github.com/beinex/projectsphere/backend/internal/dto"
	"github.com/beinex/projectsphere/backend/internal/util"
	"github.com/google/uuid"
)

type ActivityService struct {
	client *ent.Client
}

func NewActivityService(client *ent.Client) *ActivityService {
	return &ActivityService{client: client}
}

func (s *ActivityService) GetTenantDashboard(ctx context.Context, tenantID, userID uuid.UUID, role string) (*dto.TenantDashboardResponse, error) {
	projQuery := s.client.Project.Query().Where(project.TenantIDEQ(tenantID))
	taskQuery := s.client.Task.Query().Where(task.TenantIDEQ(tenantID))

	if role == string(user.RoleTEAM_MEMBER) {
		projQuery = projQuery.Where(
			project.Or(
				project.ManagerIDEQ(userID),
				project.HasMembersWith(projectmember.UserIDEQ(userID)),
			),
		)
		taskQuery = taskQuery.Where(task.AssigneeIDEQ(userID))
	}

	totalProjects, err := projQuery.Count(ctx)
	if err != nil {
		return nil, err
	}
	activeProjects, err := projQuery.Clone().Where(project.StatusEQ(project.StatusACTIVE)).Count(ctx)
	if err != nil {
		return nil, err
	}
	totalTasks, err := taskQuery.Count(ctx)
	if err != nil {
		return nil, err
	}
	overdueTasks, err := taskQuery.Clone().
		Where(
			task.DueDateLT(time.Now()),
			task.StatusNEQ(task.StatusDONE),
		).
		Count(ctx)
	if err != nil {
		return nil, err
	}

	statusCounts := map[string]int{
		"TODO":        0,
		"IN_PROGRESS": 0,
		"IN_REVIEW":   0,
		"DONE":        0,
	}
	for st := range statusCounts {
		cnt, err := taskQuery.Clone().Where(task.StatusEQ(task.Status(st))).Count(ctx)
		if err != nil {
			return nil, err
		}
		statusCounts[st] = cnt
	}

	recentLogs, err := s.client.AuditLog.Query().
		Where(auditlog.TenantIDEQ(tenantID)).
		Order(ent.Desc(auditlog.FieldCreatedAt)).
		Limit(10).
		WithActor().
		All(ctx)
	if err != nil {
		return nil, err
	}

	activity := make([]dto.AuditLogResponse, 0, len(recentLogs))
	for _, l := range recentLogs {
		var actorName string
		if l.Edges.Actor != nil {
			actorName = l.Edges.Actor.FullName
		}
		activity = append(activity, dto.AuditLogResponse{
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

	return &dto.TenantDashboardResponse{
		TotalProjects:  totalProjects,
		ActiveProjects: activeProjects,
		TotalTasks:     totalTasks,
		OverdueTasks:   overdueTasks,
		TasksByStatus:  statusCounts,
		RecentActivity: activity,
	}, nil
}

func (s *ActivityService) ListNotifications(ctx context.Context, tenantID, userID uuid.UUID, q util.ListQuery) ([]dto.NotificationResponse, int, error) {
	query := s.client.Notification.Query().
		Where(notification.TenantIDEQ(tenantID), notification.UserIDEQ(userID))

	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	rows, err := query.
		Order(ent.Desc(notification.FieldCreatedAt)).
		Offset((q.Page - 1) * q.PageSize).
		Limit(q.PageSize).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}

	res := make([]dto.NotificationResponse, 0, len(rows))
	for _, n := range rows {
		res = append(res, dto.NotificationResponse{
			ID:        n.ID,
			Title:     n.Title,
			Message:   n.Message,
			Type:      n.Type,
			IsRead:    n.IsRead,
			EntityID:  n.EntityID,
			CreatedAt: n.CreatedAt,
		})
	}
	return res, total, nil
}

func (s *ActivityService) MarkNotificationRead(ctx context.Context, tenantID, userID, notifID uuid.UUID) error {
	updated, err := s.client.Notification.Update().
		Where(
			notification.IDEQ(notifID),
			notification.TenantIDEQ(tenantID),
			notification.UserIDEQ(userID),
		).
		SetIsRead(true).
		Save(ctx)
	if err != nil {
		return err
	}
	if updated == 0 {
		return domain.NewNotFoundError("Notification not found")
	}
	return nil
}

func (s *ActivityService) MarkAllNotificationsRead(ctx context.Context, tenantID, userID uuid.UUID) error {
	_, err := s.client.Notification.Update().
		Where(
			notification.TenantIDEQ(tenantID),
			notification.UserIDEQ(userID),
			notification.IsReadEQ(false),
		).
		SetIsRead(true).
		Save(ctx)
	return err
}

func (s *ActivityService) ListAuditLogs(ctx context.Context, tenantID uuid.UUID, q util.ListQuery) ([]dto.AuditLogResponse, int, error) {
	query := s.client.AuditLog.Query().Where(auditlog.TenantIDEQ(tenantID))
	if q.Search != "" {
		query = query.Where(
			auditlog.Or(
				auditlog.ActionContainsFold(q.Search),
				auditlog.EntityTypeContainsFold(q.Search),
			),
		)
	}

	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	rows, err := query.
		Order(ent.Desc(auditlog.FieldCreatedAt)).
		Offset((q.Page - 1) * q.PageSize).
		Limit(q.PageSize).
		WithActor().
		All(ctx)
	if err != nil {
		return nil, 0, err
	}

	res := make([]dto.AuditLogResponse, 0, len(rows))
	for _, l := range rows {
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
