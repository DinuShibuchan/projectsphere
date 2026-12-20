package handler

import (
	"net/http"
	"strings"

	"github.com/beinex/projectsphere/backend/ent"
	"github.com/beinex/projectsphere/backend/ent/tenant"
	"github.com/beinex/projectsphere/backend/ent/user"
	"github.com/beinex/projectsphere/backend/internal/config"
	"github.com/beinex/projectsphere/backend/internal/domain"
	"github.com/beinex/projectsphere/backend/internal/middleware"
	"github.com/beinex/projectsphere/backend/internal/util"
	"github.com/beinex/projectsphere/backend/internal/ws"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type WSHandler struct {
	client *ent.Client
	cfg    *config.Config
	hub    *ws.Hub
}

func NewWSHandler(client *ent.Client, cfg *config.Config, hub *ws.Hub) *WSHandler {
	return &WSHandler{client: client, cfg: cfg, hub: hub}
}

// ServeWS upgrades an authenticated tenant user connection to WebSocket.
func (h *WSHandler) ServeWS(c *gin.Context) {
	tokenStr := strings.TrimSpace(c.Query("token"))
	if tokenStr == "" {
		authHeader := c.GetHeader("Authorization")
		if strings.HasPrefix(authHeader, "Bearer ") {
			tokenStr = strings.TrimPrefix(authHeader, "Bearer ")
		}
	}
	if tokenStr == "" {
		util.HandleError(c, domain.NewUnauthorizedError("Missing WebSocket authentication token"))
		return
	}

	claims, err := util.ParseToken(tokenStr, h.cfg.JWTSecret)
	if err != nil {
		util.HandleError(c, domain.NewUnauthorizedError("Invalid or expired token"))
		return
	}

	u, err := h.client.User.Query().
		Where(user.IDEQ(claims.UserID)).
		WithTenant().
		Only(c.Request.Context())
	if err != nil || !u.IsActive {
		util.HandleError(c, domain.NewUnauthorizedError("Account unavailable or deactivated"))
		return
	}

	// SUPER_ADMIN does not have unrestricted access to tenant business records/streams.
	if u.Role == user.RoleSUPER_ADMIN {
		util.HandleError(c, domain.NewForbiddenError("Platform Super Admins cannot subscribe to tenant task streams"))
		return
	}

	if u.TenantID == nil || u.Edges.Tenant == nil || u.Edges.Tenant.Status != tenant.StatusACTIVE {
		util.HandleError(c, domain.NewInactiveError("Organization workspace is suspended"))
		return
	}

	upgrader := websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			origin := r.Header.Get("Origin")
			if origin == "" {
				return true
			}
			for _, allowed := range h.cfg.CORSOrigins {
				if origin == allowed {
					return true
				}
			}
			// Also allow same-host Nginx proxy origin
			return strings.HasPrefix(origin, "http://localhost") || strings.HasPrefix(origin, "https://localhost")
		},
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	h.hub.Register(conn, u.ID, *u.TenantID, string(u.Role))
}

// GetPresence returns the list of currently online user IDs in the caller's tenant.
func (h *WSHandler) GetPresence(c *gin.Context) {
	tenantID, ok := middleware.MustTenantID(c)
	if !ok {
		util.HandleError(c, domain.NewForbiddenError("Tenant context required"))
		return
	}
	util.OK(c, gin.H{"online_user_ids": h.hub.OnlineUserIDs(tenantID)})
}
