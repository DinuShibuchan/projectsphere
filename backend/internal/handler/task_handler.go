package handler

import (
	"fmt"
	"net/http"

	"github.com/beinex/projectsphere/backend/internal/domain"
	"github.com/beinex/projectsphere/backend/internal/dto"
	"github.com/beinex/projectsphere/backend/internal/middleware"
	"github.com/beinex/projectsphere/backend/internal/service"
	"github.com/beinex/projectsphere/backend/internal/util"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type TaskHandler struct {
	taskSvc *service.TaskService
}

func NewTaskHandler(taskSvc *service.TaskService) *TaskHandler {
	return &TaskHandler{taskSvc: taskSvc}
}

func (h *TaskHandler) ListTasks(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	userID, _ := middleware.MustUserID(c)
	role := middleware.MustRole(c)
	q := util.ParseListQuery(c, "created_at")

	var projectID *uuid.UUID
	if raw := c.Query("project_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			util.HandleError(c, domain.NewValidationError("Invalid project_id"))
			return
		}
		projectID = &parsed
	}

	rows, total, err := h.taskSvc.ListTasks(
		c.Request.Context(), tenantID, userID, role, q,
		projectID, c.Query("status"), c.Query("priority"), false,
	)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.Paginated(c, rows, q.Page, q.PageSize, total)
}

func (h *TaskHandler) ListMyTasks(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	userID, _ := middleware.MustUserID(c)
	role := middleware.MustRole(c)
	q := util.ParseListQuery(c, "created_at")

	rows, total, err := h.taskSvc.ListTasks(
		c.Request.Context(), tenantID, userID, role, q,
		nil, c.Query("status"), c.Query("priority"), true,
	)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.Paginated(c, rows, q.Page, q.PageSize, total)
}

func (h *TaskHandler) CreateTask(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	actorID, _ := middleware.MustUserID(c)
	projectID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.HandleError(c, domain.NewValidationError("Invalid project ID"))
		return
	}
	var req dto.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.HandleError(c, domain.NewValidationError(err.Error()))
		return
	}
	res, err := h.taskSvc.CreateTask(c.Request.Context(), tenantID, actorID, projectID, req)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.Created(c, res)
}

func (h *TaskHandler) GetTask(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	userID, _ := middleware.MustUserID(c)
	role := middleware.MustRole(c)
	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.HandleError(c, domain.NewValidationError("Invalid task ID"))
		return
	}
	res, err := h.taskSvc.GetTask(c.Request.Context(), tenantID, userID, role, taskID)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.OK(c, res)
}

func (h *TaskHandler) UpdateTask(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	actorID, _ := middleware.MustUserID(c)
	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.HandleError(c, domain.NewValidationError("Invalid task ID"))
		return
	}
	var req dto.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.HandleError(c, domain.NewValidationError(err.Error()))
		return
	}
	res, err := h.taskSvc.UpdateTask(c.Request.Context(), tenantID, actorID, taskID, req)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.OK(c, res)
}

func (h *TaskHandler) UpdateTaskStatus(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	actorID, _ := middleware.MustUserID(c)
	role := middleware.MustRole(c)
	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.HandleError(c, domain.NewValidationError("Invalid task ID"))
		return
	}
	var req dto.UpdateTaskStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.HandleError(c, domain.NewValidationError(err.Error()))
		return
	}
	res, err := h.taskSvc.UpdateTaskStatus(c.Request.Context(), tenantID, actorID, role, taskID, req.Status)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.OK(c, res)
}

func (h *TaskHandler) DeleteTask(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	actorID, _ := middleware.MustUserID(c)
	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.HandleError(c, domain.NewValidationError("Invalid task ID"))
		return
	}
	if err := h.taskSvc.DeleteTask(c.Request.Context(), tenantID, actorID, taskID); err != nil {
		util.HandleError(c, err)
		return
	}
	util.OK(c, gin.H{"deleted": true})
}

func (h *TaskHandler) ListComments(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	userID, _ := middleware.MustUserID(c)
	role := middleware.MustRole(c)
	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.HandleError(c, domain.NewValidationError("Invalid task ID"))
		return
	}
	res, err := h.taskSvc.ListComments(c.Request.Context(), tenantID, userID, role, taskID)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.OK(c, res)
}

func (h *TaskHandler) AddComment(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	actorID, _ := middleware.MustUserID(c)
	role := middleware.MustRole(c)
	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.HandleError(c, domain.NewValidationError("Invalid task ID"))
		return
	}
	var req dto.CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.HandleError(c, domain.NewValidationError(err.Error()))
		return
	}
	res, err := h.taskSvc.AddComment(c.Request.Context(), tenantID, actorID, role, taskID, req.Body)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.Created(c, res)
}

func (h *TaskHandler) ListAttachments(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	userID, _ := middleware.MustUserID(c)
	role := middleware.MustRole(c)
	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.HandleError(c, domain.NewValidationError("Invalid task ID"))
		return
	}
	res, err := h.taskSvc.ListAttachments(c.Request.Context(), tenantID, userID, role, taskID)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.OK(c, res)
}

func (h *TaskHandler) UploadAttachment(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	actorID, _ := middleware.MustUserID(c)
	role := middleware.MustRole(c)
	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.HandleError(c, domain.NewValidationError("Invalid task ID"))
		return
	}
	fh, err := c.FormFile("file")
	if err != nil {
		util.HandleError(c, domain.NewValidationError("File field 'file' is required"))
		return
	}
	res, err := h.taskSvc.UploadAttachment(c.Request.Context(), tenantID, actorID, role, taskID, fh)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.Created(c, res)
}

func (h *TaskHandler) DownloadAttachment(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	userID, _ := middleware.MustUserID(c)
	role := middleware.MustRole(c)
	attID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.HandleError(c, domain.NewValidationError("Invalid attachment ID"))
		return
	}
	att, fullPath, err := h.taskSvc.GetAttachmentForDownload(c.Request.Context(), tenantID, userID, role, attID)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", att.OriginalName))
	c.Header("Content-Type", att.MimeType)
	c.Header("X-Content-Type-Options", "nosniff")
	c.File(fullPath)
	if c.Writer.Status() == http.StatusNotFound {
		util.HandleError(c, domain.NewNotFoundError("Attachment file not found on storage"))
	}
}

func (h *TaskHandler) DeleteAttachment(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	actorID, _ := middleware.MustUserID(c)
	role := middleware.MustRole(c)
	attID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.HandleError(c, domain.NewValidationError("Invalid attachment ID"))
		return
	}
	if err := h.taskSvc.DeleteAttachment(c.Request.Context(), tenantID, actorID, role, attID); err != nil {
		util.HandleError(c, err)
		return
	}
	util.OK(c, gin.H{"deleted": true})
}
