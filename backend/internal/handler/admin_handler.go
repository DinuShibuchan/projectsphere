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

type AdminHandler struct {
	adminSvc *service.AdminService
}

func NewAdminHandler(adminSvc *service.AdminService) *AdminHandler {
	return &AdminHandler{adminSvc: adminSvc}
}

// Dashboard godoc
// @Summary      Platform Super Admin dashboard stats
// @Tags         Platform Admin
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} util.DataEnvelope
// @Router       /admin/dashboard [get]
func (h *AdminHandler) Dashboard(c *gin.Context) {
	res, err := h.adminSvc.GetDashboard(c.Request.Context())
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.OK(c, res)
}

// ListTenants godoc
// @Summary      List all registered organizations
// @Tags         Platform Admin
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} util.PaginatedEnvelope
// @Router       /admin/tenants [get]
func (h *AdminHandler) ListTenants(c *gin.Context) {
	q := util.ParseListQuery(c, "created_at")
	statusFilter := c.Query("status")
	rows, total, err := h.adminSvc.ListTenants(c.Request.Context(), q, statusFilter)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.Paginated(c, rows, q.Page, q.PageSize, total)
}

// CreateTenant godoc
// @Summary      Create organization and initial ORG_ADMIN
// @Tags         Platform Admin
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body dto.CreateTenantRequest true "Organization & Admin details"
// @Success      201 {object} util.DataEnvelope
// @Router       /admin/tenants [post]
func (h *AdminHandler) CreateTenant(c *gin.Context) {
	actorID, _ := middleware.MustUserID(c)
	var req dto.CreateTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.HandleError(c, domain.NewValidationError(err.Error()))
		return
	}
	res, err := h.adminSvc.CreateTenantWithAdmin(c.Request.Context(), actorID, req)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.Created(c, res)
}

// UpdateTenantStatus godoc
// @Summary      Activate or suspend an organization
// @Tags         Platform Admin
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id path string true "Tenant UUID"
// @Param        request body dto.UpdateTenantStatusRequest true "New status"
// @Success      200 {object} util.DataEnvelope
// @Router       /admin/tenants/{id}/status [patch]
func (h *AdminHandler) UpdateTenantStatus(c *gin.Context) {
	actorID, _ := middleware.MustUserID(c)
	tenantID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.HandleError(c, domain.NewValidationError("Invalid tenant ID"))
		return
	}
	var req dto.UpdateTenantStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.HandleError(c, domain.NewValidationError(err.Error()))
		return
	}
	res, err := h.adminSvc.UpdateTenantStatus(c.Request.Context(), actorID, tenantID, req)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.OK(c, res)
}

// ListActivity godoc
// @Summary      Platform-level audit activity
// @Tags         Platform Admin
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} util.PaginatedEnvelope
// @Router       /admin/activity [get]
func (h *AdminHandler) ListActivity(c *gin.Context) {
	q := util.ParseListQuery(c, "created_at")
	rows, total, err := h.adminSvc.ListPlatformActivity(c.Request.Context(), q)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.Paginated(c, rows, q.Page, q.PageSize, total)
}

// GetSettings godoc
// @Summary      Platform settings
// @Tags         Platform Admin
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} util.DataEnvelope
// @Router       /admin/settings [get]
func (h *AdminHandler) GetSettings(c *gin.Context) {
	util.OK(c, h.adminSvc.GetSettings())
}
