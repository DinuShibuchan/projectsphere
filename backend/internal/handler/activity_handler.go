package handler

import (
	"github.com/beinex/projectsphere/backend/internal/domain"
	"github.com/beinex/projectsphere/backend/internal/middleware"
	"github.com/beinex/projectsphere/backend/internal/service"
	"github.com/beinex/projectsphere/backend/internal/util"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ActivityHandler struct {
	activitySvc *service.ActivityService
}

func NewActivityHandler(activitySvc *service.ActivityService) *ActivityHandler {
	return &ActivityHandler{activitySvc: activitySvc}
}

func (h *ActivityHandler) Dashboard(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	userID, _ := middleware.MustUserID(c)
	role := middleware.MustRole(c)

	res, err := h.activitySvc.GetTenantDashboard(c.Request.Context(), tenantID, userID, role)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.OK(c, res)
}

func (h *ActivityHandler) ListNotifications(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	userID, _ := middleware.MustUserID(c)
	q := util.ParseListQuery(c, "created_at")

	rows, total, err := h.activitySvc.ListNotifications(c.Request.Context(), tenantID, userID, q)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.Paginated(c, rows, q.Page, q.PageSize, total)
}

func (h *ActivityHandler) MarkNotificationRead(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	userID, _ := middleware.MustUserID(c)
	notifID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.HandleError(c, domain.NewValidationError("Invalid notification ID"))
		return
	}
	if err := h.activitySvc.MarkNotificationRead(c.Request.Context(), tenantID, userID, notifID); err != nil {
		util.HandleError(c, err)
		return
	}
	util.OK(c, gin.H{"read": true})
}

func (h *ActivityHandler) MarkAllNotificationsRead(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	userID, _ := middleware.MustUserID(c)
	if err := h.activitySvc.MarkAllNotificationsRead(c.Request.Context(), tenantID, userID); err != nil {
		util.HandleError(c, err)
		return
	}
	util.OK(c, gin.H{"read_all": true})
}

func (h *ActivityHandler) ListAuditLogs(c *gin.Context) {
	tenantID, _ := middleware.MustTenantID(c)
	q := util.ParseListQuery(c, "created_at")

	rows, total, err := h.activitySvc.ListAuditLogs(c.Request.Context(), tenantID, q)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.Paginated(c, rows, q.Page, q.PageSize, total)
}
