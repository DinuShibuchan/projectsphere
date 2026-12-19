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

type OrgHandler struct {
	orgSvc *service.OrgService
}

func NewOrgHandler(orgSvc *service.OrgService) *OrgHandler {
	return &OrgHandler{orgSvc: orgSvc}
}

func (h *OrgHandler) GetOrganization(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	res, err := h.orgSvc.GetOrganization(c.Request.Context(), tenantID)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.OK(c, res)
}

func (h *OrgHandler) UpdateOrganization(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	actorID, _ := middleware.MustUserID(c)
	var req dto.UpdateOrganizationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.HandleError(c, domain.NewValidationError(err.Error()))
		return
	}
	res, err := h.orgSvc.UpdateOrganization(c.Request.Context(), tenantID, actorID, req)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.OK(c, res)
}

func (h *OrgHandler) ListUsers(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	q := util.ParseListQuery(c, "created_at")
	roleFilter := c.Query("role")
	rows, total, err := h.orgSvc.ListUsers(c.Request.Context(), tenantID, q, roleFilter)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.Paginated(c, rows, q.Page, q.PageSize, total)
}

func (h *OrgHandler) CreateUser(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	actorID, _ := middleware.MustUserID(c)
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.HandleError(c, domain.NewValidationError(err.Error()))
		return
	}
	res, err := h.orgSvc.CreateUser(c.Request.Context(), tenantID, actorID, req)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.Created(c, res)
}

func (h *OrgHandler) UpdateUser(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	actorID, _ := middleware.MustUserID(c)
	targetID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.HandleError(c, domain.NewValidationError("Invalid user ID"))
		return
	}
	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.HandleError(c, domain.NewValidationError(err.Error()))
		return
	}
	res, err := h.orgSvc.UpdateUser(c.Request.Context(), tenantID, actorID, targetID, req)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.OK(c, res)
}

func (h *OrgHandler) UpdateUserStatus(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	actorID, _ := middleware.MustUserID(c)
	targetID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.HandleError(c, domain.NewValidationError("Invalid user ID"))
		return
	}
	var req dto.UpdateUserStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.HandleError(c, domain.NewValidationError(err.Error()))
		return
	}
	res, err := h.orgSvc.UpdateUserStatus(c.Request.Context(), tenantID, actorID, targetID, req.IsActive)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.OK(c, res)
}
