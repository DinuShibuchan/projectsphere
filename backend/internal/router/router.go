package router

import (
	"database/sql"
	"net/http"

	"github.com/beinex/projectsphere/backend/ent"
	"github.com/beinex/projectsphere/backend/internal/config"
	"github.com/beinex/projectsphere/backend/internal/handler"
	"github.com/beinex/projectsphere/backend/internal/middleware"
	"github.com/beinex/projectsphere/backend/internal/service"
	"github.com/beinex/projectsphere/backend/internal/ws"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func Setup(client *ent.Client, db *sql.DB, cfg *config.Config) *gin.Engine {
	if cfg.GinMode == gin.ReleaseMode {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), middleware.CORSMiddleware(cfg.CORSOrigins))

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		if db != nil {
			if err := db.PingContext(c.Request.Context()); err != nil {
				c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "database": "disconnected"})
				return
			}
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "projectsphere-api"})
	})

	// Swagger UI
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// WebSocket hub
	wsHub := ws.NewHub()

	// Services
	authSvc := service.NewAuthService(client, cfg)
	adminSvc := service.NewAdminService(client, cfg)
	orgSvc := service.NewOrgService(client)
	projSvc := service.NewProjectService(client)
	taskSvc := service.NewTaskService(client, cfg, wsHub)
	actSvc := service.NewActivityService(client)

	// Handlers
	authH := handler.NewAuthHandler(authSvc)
	adminH := handler.NewAdminHandler(adminSvc)
	orgH := handler.NewOrgHandler(orgSvc)
	projH := handler.NewProjectHandler(projSvc)
	taskH := handler.NewTaskHandler(taskSvc)
	actH := handler.NewActivityHandler(actSvc)
	wsH := handler.NewWSHandler(client, cfg, wsHub)

	v1 := r.Group("/api/v1")
	{
		// Public auth & WebSocket (JWT validated inside ServeWS)
		v1.POST("/auth/login", authH.Login)
		v1.GET("/ws", wsH.ServeWS)

		// Authenticated routes
		auth := v1.Group("")
		auth.Use(middleware.AuthMiddleware(client, cfg.JWTSecret))
		{
			auth.POST("/auth/logout", authH.Logout)
			auth.GET("/auth/me", authH.Me)
			auth.PATCH("/auth/password", authH.ChangePassword)

			// Platform Super Admin ONLY (blocked from tenant business records)
			admin := auth.Group("/admin")
			admin.Use(middleware.RequireRoles("SUPER_ADMIN"))
			{
				admin.GET("/dashboard", adminH.Dashboard)
				admin.GET("/tenants", adminH.ListTenants)
				admin.POST("/tenants", adminH.CreateTenant)
				admin.PATCH("/tenants/:id/status", adminH.UpdateTenantStatus)
				admin.GET("/activity", adminH.ListActivity)
				admin.GET("/settings", adminH.GetSettings)
			}

			// Tenant Workspace Routes (SUPER_ADMIN explicitly excluded)
			tenantGroup := auth.Group("")
			tenantGroup.Use(middleware.RequireRoles("ORG_ADMIN", "PROJECT_MANAGER", "TEAM_MEMBER"))
			{
				// Dashboard & Presence
				tenantGroup.GET("/dashboard", actH.Dashboard)
				tenantGroup.GET("/presence", wsH.GetPresence)

				// Organization & Users
				tenantGroup.GET("/organization", orgH.GetOrganization)
				tenantGroup.PUT("/organization", middleware.RequireRoles("ORG_ADMIN"), orgH.UpdateOrganization)

				tenantGroup.GET("/users", middleware.RequireRoles("ORG_ADMIN", "PROJECT_MANAGER"), orgH.ListUsers)
				tenantGroup.POST("/users", middleware.RequireRoles("ORG_ADMIN"), orgH.CreateUser)
				tenantGroup.PUT("/users/:id", middleware.RequireRoles("ORG_ADMIN"), orgH.UpdateUser)
				tenantGroup.PATCH("/users/:id/status", middleware.RequireRoles("ORG_ADMIN"), orgH.UpdateUserStatus)

				// Projects
				tenantGroup.GET("/projects", projH.ListProjects)
				tenantGroup.POST("/projects", middleware.RequireRoles("ORG_ADMIN", "PROJECT_MANAGER"), projH.CreateProject)
				tenantGroup.GET("/projects/:id", projH.GetProject)
				tenantGroup.PUT("/projects/:id", middleware.RequireRoles("ORG_ADMIN", "PROJECT_MANAGER"), projH.UpdateProject)
				tenantGroup.DELETE("/projects/:id", middleware.RequireRoles("ORG_ADMIN", "PROJECT_MANAGER"), projH.DeleteProject)
				tenantGroup.GET("/projects/:id/members", projH.ListMembers)
				tenantGroup.POST("/projects/:id/members", middleware.RequireRoles("ORG_ADMIN", "PROJECT_MANAGER"), projH.AddMember)
				tenantGroup.DELETE("/projects/:id/members/:userId", middleware.RequireRoles("ORG_ADMIN", "PROJECT_MANAGER"), projH.RemoveMember)

				// Tasks & My Tasks
				tenantGroup.GET("/tasks", taskH.ListTasks)
				tenantGroup.GET("/tasks/my", taskH.ListMyTasks)
				tenantGroup.POST("/projects/:id/tasks", middleware.RequireRoles("ORG_ADMIN", "PROJECT_MANAGER"), taskH.CreateTask)
				tenantGroup.GET("/tasks/:id", taskH.GetTask)
				tenantGroup.PUT("/tasks/:id", middleware.RequireRoles("ORG_ADMIN", "PROJECT_MANAGER"), taskH.UpdateTask)
				tenantGroup.PATCH("/tasks/:id/status", taskH.UpdateTaskStatus)
				tenantGroup.DELETE("/tasks/:id", middleware.RequireRoles("ORG_ADMIN", "PROJECT_MANAGER"), taskH.DeleteTask)

				// Comments & Attachments
				tenantGroup.GET("/tasks/:id/comments", taskH.ListComments)
				tenantGroup.POST("/tasks/:id/comments", taskH.AddComment)
				tenantGroup.GET("/tasks/:id/attachments", taskH.ListAttachments)
				tenantGroup.POST("/tasks/:id/attachments", taskH.UploadAttachment)
				tenantGroup.GET("/attachments/:id/download", taskH.DownloadAttachment)
				tenantGroup.DELETE("/attachments/:id", taskH.DeleteAttachment)

				// Notifications & Audit Logs
				tenantGroup.GET("/notifications", actH.ListNotifications)
				tenantGroup.PATCH("/notifications/:id/read", actH.MarkNotificationRead)
				tenantGroup.PATCH("/notifications/read-all", actH.MarkAllNotificationsRead)
				tenantGroup.GET("/audit-logs", middleware.RequireRoles("ORG_ADMIN", "PROJECT_MANAGER"), actH.ListAuditLogs)
			}
		}
	}

	return r
}
