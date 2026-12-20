package service

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/beinex/projectsphere/backend/ent"
	"github.com/beinex/projectsphere/backend/ent/project"
	"github.com/beinex/projectsphere/backend/ent/projectmember"
	"github.com/beinex/projectsphere/backend/ent/task"
	"github.com/beinex/projectsphere/backend/ent/taskattachment"
	"github.com/beinex/projectsphere/backend/ent/taskcomment"
	"github.com/beinex/projectsphere/backend/ent/user"
	"github.com/beinex/projectsphere/backend/internal/config"
	"github.com/beinex/projectsphere/backend/internal/database"
	"github.com/beinex/projectsphere/backend/internal/domain"
	"github.com/beinex/projectsphere/backend/internal/dto"
	"github.com/beinex/projectsphere/backend/internal/util"
	"github.com/beinex/projectsphere/backend/internal/ws"
	"github.com/google/uuid"
)

var allowedMimeTypes = map[string]bool{
	"application/pdf": true,
	"text/plain":      true,
	"text/csv":        true,
	"image/png":       true,
	"image/jpeg":      true,
	"image/webp":      true,
	"application/zip": true,
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":       true,
}

type TaskService struct {
	client *ent.Client
	cfg    *config.Config
	hub    *ws.Hub
}

func NewTaskService(client *ent.Client, cfg *config.Config, hub *ws.Hub) *TaskService {
	return &TaskService{client: client, cfg: cfg, hub: hub}
}

func (s *TaskService) ListTasks(ctx context.Context, tenantID, userID uuid.UUID, role string, q util.ListQuery, projectID *uuid.UUID, statusFilter, priorityFilter string, myOnly bool) ([]dto.TaskResponse, int, error) {
	query := s.client.Task.Query().Where(task.TenantIDEQ(tenantID))

	if projectID != nil {
		query = query.Where(task.ProjectIDEQ(*projectID))
	}
	if myOnly {
		query = query.Where(task.AssigneeIDEQ(userID))
	} else if role == string(user.RoleTEAM_MEMBER) {
		query = query.Where(
			task.Or(
				task.AssigneeIDEQ(userID),
				task.HasProjectWith(project.HasMembersWith(projectmember.UserIDEQ(userID))),
			),
		)
	}

	if q.Search != "" {
		query = query.Where(
			task.Or(
				task.TitleContainsFold(q.Search),
				task.DescriptionContainsFold(q.Search),
			),
		)
	}
	if statusFilter != "" {
		query = query.Where(task.StatusEQ(task.Status(statusFilter)))
	}
	if priorityFilter != "" {
		query = query.Where(task.PriorityEQ(task.Priority(priorityFilter)))
	}

	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	if q.SortDir == "asc" {
		query = query.Order(ent.Asc(task.FieldCreatedAt))
	} else {
		query = query.Order(ent.Desc(task.FieldCreatedAt))
	}

	rows, err := query.
		Offset((q.Page - 1) * q.PageSize).
		Limit(q.PageSize).
		WithProject().
		WithAssignee().
		All(ctx)
	if err != nil {
		return nil, 0, err
	}

	res := make([]dto.TaskResponse, 0, len(rows))
	for _, t := range rows {
		res = append(res, toTaskResponse(t))
	}
	return res, total, nil
}

// CreateTask atomically creates a task, notifies the assignee (if any), and logs an audit entry.
func (s *TaskService) CreateTask(ctx context.Context, tenantID, actorID, projectID uuid.UUID, req dto.CreateTaskRequest) (*dto.TaskResponse, error) {
	proj, err := s.client.Project.Query().
		Where(project.IDEQ(projectID), project.TenantIDEQ(tenantID)).
		Only(ctx)
	if err != nil {
		return nil, domain.NewNotFoundError("Project not found")
	}

	if req.AssigneeID != nil {
		valid, err := s.client.User.Query().
			Where(user.IDEQ(*req.AssigneeID), user.TenantIDEQ(tenantID), user.IsActiveEQ(true)).
			Exist(ctx)
		if err != nil {
			return nil, err
		}
		if !valid {
			return nil, domain.NewValidationError("Assignee must be an active user in your organization")
		}
	}

	status := task.StatusTODO
	if req.Status != "" {
		status = task.Status(req.Status)
	}
	priority := task.PriorityMEDIUM
	if req.Priority != "" {
		priority = task.Priority(req.Priority)
	}

	var createdID uuid.UUID
	err = database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		builder := tx.Task.Create().
			SetTenantID(tenantID).
			SetProjectID(proj.ID).
			SetTitle(strings.TrimSpace(req.Title)).
			SetDescription(strings.TrimSpace(req.Description)).
			SetStatus(status).
			SetPriority(priority).
			SetCreatedByID(actorID)

		if req.DueDate != nil {
			builder.SetDueDate(*req.DueDate)
		}
		if req.AssigneeID != nil {
			builder.SetAssigneeID(*req.AssigneeID)
		}

		t, err := builder.Save(ctx)
		if err != nil {
			return err
		}
		createdID = t.ID

		if req.AssigneeID != nil && *req.AssigneeID != actorID {
			if err := CreateNotificationTx(
				ctx, tx, tenantID, *req.AssigneeID,
				"New Task Assigned",
				fmt.Sprintf("You have been assigned to \"%s\" in project %s.", t.Title, proj.Name),
				"TASK_ASSIGNED",
				&t.ID,
			); err != nil {
				return err
			}
		}

		return RecordAuditTx(ctx, tx, &tenantID, &actorID, "TASK_CREATED", "TASK", &t.ID, map[string]any{
			"title":      t.Title,
			"project_id": proj.ID.String(),
		})
	})
	if err != nil {
		return nil, err
	}

	resp, err := s.GetTask(ctx, tenantID, actorID, string(user.RoleORG_ADMIN), createdID)
	if err != nil {
		return nil, err
	}
	members := s.projectMemberSet(ctx, proj.ID)
	s.hub.BroadcastTaskEvent(tenantID, "TASK_CREATED", resp, resp.AssigneeID, members)
	if req.AssigneeID != nil && *req.AssigneeID != actorID {
		s.hub.SendToUser(tenantID, *req.AssigneeID, "NOTIFICATION_CREATED", map[string]any{
			"title":     "New Task Assigned",
			"message":   fmt.Sprintf("You have been assigned to \"%s\" in project %s.", resp.Title, proj.Name),
			"entity_id": resp.ID,
		})
	}
	return resp, nil
}

func (s *TaskService) GetTask(ctx context.Context, tenantID, userID uuid.UUID, role string, taskID uuid.UUID) (*dto.TaskResponse, error) {
	t, err := s.findAccessibleTask(ctx, tenantID, userID, role, taskID)
	if err != nil {
		return nil, err
	}
	resp := toTaskResponse(t)
	return &resp, nil
}

func (s *TaskService) UpdateTask(ctx context.Context, tenantID, actorID, taskID uuid.UUID, req dto.UpdateTaskRequest) (*dto.TaskResponse, error) {
	existing, err := s.client.Task.Query().
		Where(task.IDEQ(taskID), task.TenantIDEQ(tenantID)).
		WithProject().
		Only(ctx)
	if err != nil {
		return nil, domain.NewNotFoundError("Task not found")
	}

	if req.AssigneeID != nil {
		valid, err := s.client.User.Query().
			Where(user.IDEQ(*req.AssigneeID), user.TenantIDEQ(tenantID), user.IsActiveEQ(true)).
			Exist(ctx)
		if err != nil {
			return nil, err
		}
		if !valid {
			return nil, domain.NewValidationError("Assignee must be an active user in your organization")
		}
	}

	err = database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		updater := tx.Task.UpdateOneID(existing.ID).
			SetTitle(strings.TrimSpace(req.Title)).
			SetDescription(strings.TrimSpace(req.Description)).
			SetStatus(task.Status(req.Status)).
			SetPriority(task.Priority(req.Priority))

		if req.DueDate != nil {
			updater.SetDueDate(*req.DueDate)
		} else {
			updater.ClearDueDate()
		}
		if req.AssigneeID != nil {
			updater.SetAssigneeID(*req.AssigneeID)
		} else {
			updater.ClearAssigneeID()
		}

		updated, err := updater.Save(ctx)
		if err != nil {
			return err
		}

		// Notify new assignee if assignment changed.
		if req.AssigneeID != nil && (existing.AssigneeID == nil || *existing.AssigneeID != *req.AssigneeID) && *req.AssigneeID != actorID {
			if err := CreateNotificationTx(
				ctx, tx, tenantID, *req.AssigneeID,
				"Task Assigned",
				fmt.Sprintf("You have been assigned to task \"%s\".", updated.Title),
				"TASK_ASSIGNED",
				&updated.ID,
			); err != nil {
				return err
			}
		}

		return RecordAuditTx(ctx, tx, &tenantID, &actorID, "TASK_UPDATED", "TASK", &updated.ID, map[string]any{
			"status": string(updated.Status),
		})
	})
	if err != nil {
		return nil, err
	}

	resp, err := s.GetTask(ctx, tenantID, actorID, string(user.RoleORG_ADMIN), taskID)
	if err != nil {
		return nil, err
	}
	members := s.projectMemberSet(ctx, resp.ProjectID)
	s.hub.BroadcastTaskEvent(tenantID, "TASK_UPDATED", resp, resp.AssigneeID, members)
	if req.AssigneeID != nil && (existing.AssigneeID == nil || *existing.AssigneeID != *req.AssigneeID) && *req.AssigneeID != actorID {
		s.hub.SendToUser(tenantID, *req.AssigneeID, "NOTIFICATION_CREATED", map[string]any{
			"title":     "Task Assigned",
			"message":   fmt.Sprintf("You have been assigned to task \"%s\".", resp.Title),
			"entity_id": resp.ID,
		})
	}
	return resp, nil
}

func (s *TaskService) UpdateTaskStatus(ctx context.Context, tenantID, actorID uuid.UUID, role string, taskID uuid.UUID, status string) (*dto.TaskResponse, error) {
	t, err := s.findAccessibleTask(ctx, tenantID, actorID, role, taskID)
	if err != nil {
		return nil, err
	}

	if role == string(user.RoleTEAM_MEMBER) {
		if t.AssigneeID == nil || *t.AssigneeID != actorID {
			return nil, domain.NewForbiddenError("Team members can only update status on their own assigned tasks")
		}
	}

	err = database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		if _, err := tx.Task.UpdateOneID(t.ID).SetStatus(task.Status(status)).Save(ctx); err != nil {
			return err
		}
		if t.CreatedByID != actorID {
			if err := CreateNotificationTx(
				ctx, tx, tenantID, t.CreatedByID,
				"Task Status Updated",
				fmt.Sprintf("Task \"%s\" moved to %s.", t.Title, status),
				"TASK_STATUS_UPDATED",
				&t.ID,
			); err != nil {
				return err
			}
		}
		return RecordAuditTx(ctx, tx, &tenantID, &actorID, "TASK_STATUS_UPDATED", "TASK", &t.ID, map[string]any{
			"from": string(t.Status),
			"to":   status,
		})
	})
	if err != nil {
		return nil, err
	}

	resp, err := s.GetTask(ctx, tenantID, actorID, role, taskID)
	if err != nil {
		return nil, err
	}
	members := s.projectMemberSet(ctx, resp.ProjectID)
	s.hub.BroadcastTaskEvent(tenantID, "TASK_STATUS_UPDATED", resp, resp.AssigneeID, members)
	if t.CreatedByID != actorID {
		s.hub.SendToUser(tenantID, t.CreatedByID, "NOTIFICATION_CREATED", map[string]any{
			"title":     "Task Status Updated",
			"message":   fmt.Sprintf("Task \"%s\" moved to %s.", resp.Title, status),
			"entity_id": resp.ID,
		})
	}
	return resp, nil
}

func (s *TaskService) DeleteTask(ctx context.Context, tenantID, actorID, taskID uuid.UUID) error {
	t, err := s.client.Task.Query().
		Where(task.IDEQ(taskID), task.TenantIDEQ(tenantID)).
		Only(ctx)
	if err != nil {
		return domain.NewNotFoundError("Task not found")
	}

	err = database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		if _, err := tx.TaskComment.Delete().Where(taskcomment.TaskIDEQ(t.ID)).Exec(ctx); err != nil {
			return err
		}
		if _, err := tx.TaskAttachment.Delete().Where(taskattachment.TaskIDEQ(t.ID)).Exec(ctx); err != nil {
			return err
		}
		if err := tx.Task.DeleteOneID(t.ID).Exec(ctx); err != nil {
			return err
		}
		return RecordAuditTx(ctx, tx, &tenantID, &actorID, "TASK_DELETED", "TASK", &t.ID, map[string]any{
			"title": t.Title,
		})
	})
	if err != nil {
		return err
	}
	members := s.projectMemberSet(ctx, t.ProjectID)
	s.hub.BroadcastTaskEvent(tenantID, "TASK_DELETED", map[string]any{"id": t.ID}, t.AssigneeID, members)
	return nil
}

func (s *TaskService) ListComments(ctx context.Context, tenantID, userID uuid.UUID, role string, taskID uuid.UUID) ([]dto.CommentResponse, error) {
	if _, err := s.findAccessibleTask(ctx, tenantID, userID, role, taskID); err != nil {
		return nil, err
	}

	rows, err := s.client.TaskComment.Query().
		Where(taskcomment.TaskIDEQ(taskID), taskcomment.TenantIDEQ(tenantID)).
		Order(ent.Asc(taskcomment.FieldCreatedAt)).
		WithAuthor().
		All(ctx)
	if err != nil {
		return nil, err
	}

	res := make([]dto.CommentResponse, 0, len(rows))
	for _, c := range rows {
		var authorName string
		if c.Edges.Author != nil {
			authorName = c.Edges.Author.FullName
		}
		res = append(res, dto.CommentResponse{
			ID:         c.ID,
			TaskID:     c.TaskID,
			AuthorID:   c.AuthorID,
			AuthorName: authorName,
			Body:       c.Body,
			CreatedAt:  c.CreatedAt,
		})
	}
	return res, nil
}

func (s *TaskService) AddComment(ctx context.Context, tenantID, actorID uuid.UUID, role string, taskID uuid.UUID, body string) (*dto.CommentResponse, error) {
	t, err := s.findAccessibleTask(ctx, tenantID, actorID, role, taskID)
	if err != nil {
		return nil, err
	}

	var created *ent.TaskComment
	err = database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		c, err := tx.TaskComment.Create().
			SetTenantID(tenantID).
			SetTaskID(t.ID).
			SetAuthorID(actorID).
			SetBody(strings.TrimSpace(body)).
			Save(ctx)
		if err != nil {
			return err
		}
		created = c

		if t.AssigneeID != nil && *t.AssigneeID != actorID {
			if err := CreateNotificationTx(
				ctx, tx, tenantID, *t.AssigneeID,
				"New Task Comment",
				fmt.Sprintf("A new comment was posted on \"%s\".", t.Title),
				"TASK_COMMENT",
				&t.ID,
			); err != nil {
				return err
			}
		}

		return RecordAuditTx(ctx, tx, &tenantID, &actorID, "TASK_COMMENT_ADDED", "TASK", &t.ID, nil)
	})
	if err != nil {
		return nil, err
	}

	author, _ := s.client.User.Get(ctx, actorID)
	var authorName string
	if author != nil {
		authorName = author.FullName
	}

	resp := &dto.CommentResponse{
		ID:         created.ID,
		TaskID:     created.TaskID,
		AuthorID:   created.AuthorID,
		AuthorName: authorName,
		Body:       created.Body,
		CreatedAt:  created.CreatedAt,
	}
	members := s.projectMemberSet(ctx, t.ProjectID)
	s.hub.BroadcastTaskEvent(tenantID, "TASK_COMMENT_ADDED", resp, t.AssigneeID, members)
	if t.AssigneeID != nil && *t.AssigneeID != actorID {
		s.hub.SendToUser(tenantID, *t.AssigneeID, "NOTIFICATION_CREATED", map[string]any{
			"title":     "New Task Comment",
			"message":   fmt.Sprintf("A new comment was posted on \"%s\".", t.Title),
			"entity_id": t.ID,
		})
	}
	return resp, nil
}

func (s *TaskService) projectMemberSet(ctx context.Context, projectID uuid.UUID) map[uuid.UUID]bool {
	members, err := s.client.ProjectMember.Query().
		Where(projectmember.ProjectIDEQ(projectID)).
		All(ctx)
	if err != nil {
		return nil
	}
	res := make(map[uuid.UUID]bool, len(members))
	for _, m := range members {
		res[m.UserID] = true
	}
	return res
}

func (s *TaskService) ListAttachments(ctx context.Context, tenantID, userID uuid.UUID, role string, taskID uuid.UUID) ([]dto.AttachmentResponse, error) {
	if _, err := s.findAccessibleTask(ctx, tenantID, userID, role, taskID); err != nil {
		return nil, err
	}

	rows, err := s.client.TaskAttachment.Query().
		Where(taskattachment.TaskIDEQ(taskID), taskattachment.TenantIDEQ(tenantID)).
		Order(ent.Desc(taskattachment.FieldCreatedAt)).
		WithUploadedBy().
		All(ctx)
	if err != nil {
		return nil, err
	}

	res := make([]dto.AttachmentResponse, 0, len(rows))
	for _, a := range rows {
		var uploaderName string
		if a.Edges.UploadedBy != nil {
			uploaderName = a.Edges.UploadedBy.FullName
		}
		res = append(res, dto.AttachmentResponse{
			ID:           a.ID,
			TaskID:       a.TaskID,
			UploadedByID: a.UploadedByID,
			UploadedBy:   uploaderName,
			OriginalName: a.OriginalName,
			MimeType:     a.MimeType,
			SizeBytes:    a.SizeBytes,
			CreatedAt:    a.CreatedAt,
		})
	}
	return res, nil
}

// UploadAttachment validates file size & MIME type, writes to disk under a UUID filename,
// and stores metadata in PostgreSQL transactionally.
func (s *TaskService) UploadAttachment(ctx context.Context, tenantID, actorID uuid.UUID, role string, taskID uuid.UUID, fh *multipart.FileHeader) (*dto.AttachmentResponse, error) {
	if _, err := s.findAccessibleTask(ctx, tenantID, actorID, role, taskID); err != nil {
		return nil, err
	}

	if fh.Size <= 0 || fh.Size > s.cfg.MaxUploadBytes {
		return nil, domain.NewValidationError(fmt.Sprintf("File size must be between 1 byte and %d MB", s.cfg.MaxUploadBytes/(1024*1024)))
	}

	file, err := fh.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// Sniff actual content type from the first 512 bytes and strip parameters (e.g. "; charset=utf-8").
	sniffBuf := make([]byte, 512)
	n, _ := file.Read(sniffBuf)
	detectedMime := strings.ToLower(strings.TrimSpace(strings.Split(http.DetectContentType(sniffBuf[:n]), ";")[0]))
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}

	// Allow declared Office/CSV MIME types when Zip-based or plain-text container is detected.
	mimeToStore := detectedMime
	declared := strings.ToLower(strings.TrimSpace(strings.Split(fh.Header.Get("Content-Type"), ";")[0]))
	if declared != "" && allowedMimeTypes[declared] && (detectedMime == "application/zip" || detectedMime == "application/octet-stream" || detectedMime == "text/plain") {
		mimeToStore = declared
	}
	if !allowedMimeTypes[mimeToStore] {
		return nil, domain.NewValidationError("Unsupported file type. Allowed: PDF, PNG, JPG, WEBP, TXT, CSV, ZIP, DOCX, XLSX")
	}

	tenantDir := filepath.Join(s.cfg.UploadDir, tenantID.String())
	if err := os.MkdirAll(tenantDir, 0o750); err != nil {
		return nil, err
	}

	ext := filepath.Ext(filepath.Base(fh.Filename))
	storageKey := filepath.Join(tenantID.String(), uuid.NewString()+ext)
	fullPath := filepath.Join(s.cfg.UploadDir, storageKey)

	dst, err := os.OpenFile(fullPath, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o640)
	if err != nil {
		return nil, err
	}
	written, copyErr := io.Copy(dst, io.LimitReader(file, s.cfg.MaxUploadBytes+1))
	closeErr := dst.Close()
	if copyErr != nil || closeErr != nil || written > s.cfg.MaxUploadBytes {
		_ = os.Remove(fullPath)
		return nil, domain.NewValidationError("Failed to save uploaded file")
	}

	var saved *ent.TaskAttachment
	err = database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		att, err := tx.TaskAttachment.Create().
			SetTenantID(tenantID).
			SetTaskID(taskID).
			SetUploadedByID(actorID).
			SetOriginalName(filepath.Base(fh.Filename)).
			SetStorageKey(storageKey).
			SetMimeType(mimeToStore).
			SetSizeBytes(written).
			Save(ctx)
		if err != nil {
			return err
		}
		saved = att
		return RecordAuditTx(ctx, tx, &tenantID, &actorID, "TASK_ATTACHMENT_UPLOADED", "TASK_ATTACHMENT", &att.ID, map[string]any{
			"task_id":   taskID.String(),
			"file_name": att.OriginalName,
		})
	})
	if err != nil {
		_ = os.Remove(fullPath)
		return nil, err
	}

	uploader, _ := s.client.User.Get(ctx, actorID)
	var uploaderName string
	if uploader != nil {
		uploaderName = uploader.FullName
	}

	return &dto.AttachmentResponse{
		ID:           saved.ID,
		TaskID:       saved.TaskID,
		UploadedByID: saved.UploadedByID,
		UploadedBy:   uploaderName,
		OriginalName: saved.OriginalName,
		MimeType:     saved.MimeType,
		SizeBytes:    saved.SizeBytes,
		CreatedAt:    saved.CreatedAt,
	}, nil
}

func (s *TaskService) GetAttachmentForDownload(ctx context.Context, tenantID, userID uuid.UUID, role string, attachmentID uuid.UUID) (*ent.TaskAttachment, string, error) {
	att, err := s.client.TaskAttachment.Query().
		Where(taskattachment.IDEQ(attachmentID), taskattachment.TenantIDEQ(tenantID)).
		Only(ctx)
	if err != nil {
		return nil, "", domain.NewNotFoundError("Attachment not found")
	}

	if _, err := s.findAccessibleTask(ctx, tenantID, userID, role, att.TaskID); err != nil {
		return nil, "", err
	}

	fullPath := filepath.Join(s.cfg.UploadDir, att.StorageKey)
	return att, fullPath, nil
}

func (s *TaskService) DeleteAttachment(ctx context.Context, tenantID, actorID uuid.UUID, role string, attachmentID uuid.UUID) error {
	att, err := s.client.TaskAttachment.Query().
		Where(taskattachment.IDEQ(attachmentID), taskattachment.TenantIDEQ(tenantID)).
		Only(ctx)
	if err != nil {
		return domain.NewNotFoundError("Attachment not found")
	}

	if role == string(user.RoleTEAM_MEMBER) && att.UploadedByID != actorID {
		return domain.NewForbiddenError("You can only delete attachments you uploaded")
	}

	if err := s.client.TaskAttachment.DeleteOneID(att.ID).Exec(ctx); err != nil {
		return err
	}
	_ = os.Remove(filepath.Join(s.cfg.UploadDir, att.StorageKey))
	_ = RecordAudit(ctx, s.client, &tenantID, &actorID, "TASK_ATTACHMENT_DELETED", "TASK_ATTACHMENT", &att.ID, map[string]any{
		"file_name": att.OriginalName,
	})
	return nil
}

func (s *TaskService) findAccessibleTask(ctx context.Context, tenantID, userID uuid.UUID, role string, taskID uuid.UUID) (*ent.Task, error) {
	query := s.client.Task.Query().
		Where(task.IDEQ(taskID), task.TenantIDEQ(tenantID))

	if role == string(user.RoleTEAM_MEMBER) {
		query = query.Where(
			task.Or(
				task.AssigneeIDEQ(userID),
				task.HasProjectWith(project.HasMembersWith(projectmember.UserIDEQ(userID))),
			),
		)
	}

	t, err := query.WithProject().WithAssignee().Only(ctx)
	if err != nil {
		return nil, domain.NewNotFoundError("Task not found")
	}
	return t, nil
}

func toTaskResponse(t *ent.Task) dto.TaskResponse {
	var projectName, assigneeName string
	if t.Edges.Project != nil {
		projectName = t.Edges.Project.Name
	}
	if t.Edges.Assignee != nil {
		assigneeName = t.Edges.Assignee.FullName
	}
	return dto.TaskResponse{
		ID:           t.ID,
		TenantID:     t.TenantID,
		ProjectID:    t.ProjectID,
		ProjectName:  projectName,
		Title:        t.Title,
		Description:  t.Description,
		Status:       string(t.Status),
		Priority:     string(t.Priority),
		DueDate:      t.DueDate,
		AssigneeID:   t.AssigneeID,
		AssigneeName: assigneeName,
		CreatedByID:  t.CreatedByID,
		CreatedAt:    t.CreatedAt,
		UpdatedAt:    t.UpdatedAt,
	}
}
