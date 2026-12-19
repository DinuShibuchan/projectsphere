package middleware

import (
	"net/http"
	"strings"

	"github.com/beinex/projectsphere/backend/ent"
	"github.com/beinex/projectsphere/backend/ent/tenant"
	"github.com/beinex/projectsphere/backend/ent/user"
	"github.com/beinex/projectsphere/backend/internal/domain"
	"github.com/beinex/projectsphere/backend/internal/util"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	CtxUserIDKey   = "auth_user_id"
	CtxTenantIDKey = "auth_tenant_id"
	CtxRoleKey     = "auth_role"
)

// AuthMiddleware validates the Bearer JWT, checks live user & tenant status,
// and stores user_id, tenant_id, and role in the Gin context.
func AuthMiddleware(client *ent.Client, jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			util.HandleError(c, domain.NewUnauthorizedError("Missing or invalid Authorization header"))
			c.Abort()
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := util.ParseToken(tokenStr, jwtSecret)
		if err != nil {
			util.HandleError(c, domain.NewUnauthorizedError("Invalid or expired token"))
			c.Abort()
			return
		}

		u, err := client.User.Query().
			Where(user.IDEQ(claims.UserID)).
			WithTenant().
			Only(c.Request.Context())
		if err != nil {
			util.HandleError(c, domain.NewUnauthorizedError("Account no longer exists"))
			c.Abort()
			return
		}

		if !u.IsActive {
			util.HandleError(c, domain.NewInactiveError("User account is deactivated"))
			c.Abort()
			return
		}

		if u.Role != user.RoleSUPER_ADMIN {
			if u.TenantID == nil || u.Edges.Tenant == nil {
				util.HandleError(c, domain.NewForbiddenError("User is not associated with an organization"))
				c.Abort()
				return
			}
			if u.Edges.Tenant.Status != tenant.StatusACTIVE {
				util.HandleError(c, domain.NewInactiveError("Organization workspace is suspended"))
				c.Abort()
				return
			}
			c.Set(CtxTenantIDKey, *u.TenantID)
		}

		c.Set(CtxUserIDKey, u.ID)
		c.Set(CtxRoleKey, string(u.Role))
		c.Next()
	}
}

// RequireRoles enforces Role-Based Access Control on routes.
func RequireRoles(allowed ...string) gin.HandlerFunc {
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, r := range allowed {
		allowedSet[r] = struct{}{}
	}
	return func(c *gin.Context) {
		roleVal, exists := c.Get(CtxRoleKey)
		if !exists {
			util.HandleError(c, domain.NewUnauthorizedError("Authentication required"))
			c.Abort()
			return
		}
		role, _ := roleVal.(string)
		if _, ok := allowedSet[role]; !ok {
			util.HandleError(c, domain.NewForbiddenError("You do not have permission to perform this action"))
			c.Abort()
			return
		}
		c.Next()
	}
}

// MustUserID extracts the authenticated user's UUID from Gin context.
func MustUserID(c *gin.Context) (uuid.UUID, bool) {
	v, ok := c.Get(CtxUserIDKey)
	if !ok {
		return uuid.Nil, false
	}
	id, ok := v.(uuid.UUID)
	return id, ok
}

// MustTenantID extracts the authenticated tenant's UUID from Gin context.
func MustTenantID(c *gin.Context) (uuid.UUID, bool) {
	v, ok := c.Get(CtxTenantIDKey)
	if !ok {
		return uuid.Nil, false
	}
	id, ok := v.(uuid.UUID)
	return id, ok
}

// MustRole extracts the authenticated user's role from Gin context.
func MustRole(c *gin.Context) string {
	v, _ := c.Get(CtxRoleKey)
	r, _ := v.(string)
	return r
}

// CORSMiddleware configures allowed origins for Angular frontend requests.
func CORSMiddleware(allowedOrigins []string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(allowedOrigins))
	for _, o := range allowedOrigins {
		allowed[o] = struct{}{}
	}
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if _, ok := allowed[origin]; ok {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
		}
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, Accept")
		c.Header("Access-Control-Expose-Headers", "Content-Disposition")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
