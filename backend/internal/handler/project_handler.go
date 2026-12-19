package handler

import (
	"github.com/beinex/projectsphere/backend/internal/domain"
	"github.com/beinex/projectsphere/backend/internal/dto"
	"github.com/beinex/projectsphere/backend/internal/middleware"
	"github.com/beinex/projectsphere/backend/internal/service"
	"github.com/beinex/projectsphere/backend/internal/util"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ProjectHandler struct {
	projectSvc *service.ProjectService
}

func NewProjectHandler(projectSvc *service.ProjectService) *ProjectHandler {
	return &ProjectHandler{projectSvc: projectSvc}
}

func (h *ProjectHandler) ListProjects(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	userID, _ := middleware.MustUserID(c)
	role := middleware.MustRole(c)
	q := util.ParseListQuery(c, "created_at")
	statusFilter := c.Query("status")

	rows, total, err := h.projectSvc.ListProjects(c.Request.Context(), tenantID, userID, role, q, statusFilter)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.Paginated(c, rows, q.Page, q.PageSize, total)
}

func (h *ProjectHandler) CreateProject(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	actorID, _ := middleware.MustUserID(c)
	var req dto.CreateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.HandleError(c, domain.NewValidationError(err.Error()))
		return
	}
	res, err := h.projectSvc.CreateProject(c.Request.Context(), tenantID, actorID, req)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.Created(c, res)
}

func (h *ProjectHandler) GetProject(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	userID, _ := middleware.MustUserID(c)
	role := middleware.MustRole(c)
	projectID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.HandleError(c, domain.NewValidationError("Invalid project ID"))
		return
	}
	res, err := h.projectSvc.GetProject(c.Request.Context(), tenantID, userID, role, projectID)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.OK(c, res)
}

func (h *ProjectHandler) UpdateProject(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	actorID, _ := middleware.MustUserID(c)
	projectID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.HandleError(c, domain.NewValidationError("Invalid project ID"))
		return
	}
	var req dto.UpdateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.HandleError(c, domain.NewValidationError(err.Error()))
		return
	}
	res, err := h.projectSvc.UpdateProject(c.Request.Context(), tenantID, actorID, projectID, req)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.OK(c, res)
}

func (h *ProjectHandler) DeleteProject(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	actorID, _ := middleware.MustUserID(c)
	projectID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.HandleError(c, domain.NewValidationError("Invalid project ID"))
		return
	}
	if err := h.projectSvc.DeleteProject(c.Request.Context(), tenantID, actorID, projectID); err != nil {
		util.HandleError(c, err)
		return
	}
	util.OK(c, gin.H{"deleted": true})
}

func (h *ProjectHandler) ListMembers(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	projectID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.HandleError(c, domain.NewValidationError("Invalid project ID"))
		return
	}
	res, err := h.projectSvc.ListMembers(c.Request.Context(), tenantID, projectID)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.OK(c, res)
}

func (h *ProjectHandler) AddMember(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	actorID, _ := middleware.MustUserID(c)
	projectID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.HandleError(c, domain.NewValidationError("Invalid project ID"))
		return
	}
	var req dto.AddProjectMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.HandleError(c, domain.NewValidationError(err.Error()))
		return
	}
	res, err := h.projectSvc.AddMember(c.Request.Context(), tenantID, actorID, projectID, req)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.Created(c, res)
}

func (h *ProjectHandler) RemoveMember(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	actorID, _ := middleware.MustUserID(c)
	projectID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.HandleError(c, domain.NewValidationError("Invalid project ID"))
		return
	}
	userID, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		util.HandleError(c, domain.NewValidationError("Invalid user ID"))
		return
	}
	if err := h.projectSvc.RemoveMember(c.Request.Context(), tenantID, actorID, projectID, userID); err != nil {
		util.HandleError(c, err)
		return
	}
	util.OK(c, gin.H{"removed": true})
}
