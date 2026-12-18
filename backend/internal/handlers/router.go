package handlers

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/aurex/projectsphere/backend/internal/apperr"
	"github.com/aurex/projectsphere/backend/internal/auth"
	"github.com/aurex/projectsphere/backend/internal/config"
	"github.com/aurex/projectsphere/backend/internal/docs"
	"github.com/aurex/projectsphere/backend/internal/middleware"
)

// Router registers every route with the middleware that protects it.
func (h *Handler) Router(cfg config.Config, log *slog.Logger, authn middleware.Authenticator) (*gin.Engine, error) {
	gin.SetMode(gin.ReleaseMode) // requests are logged by our own middleware
	r := gin.New()
	r.HandleMethodNotAllowed = true
	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return nil, err
	}
	r.Use(middleware.RequestID(), middleware.Logger(log), middleware.Recovery(log), middleware.SecurityHeaders(),
		middleware.CORS(cfg.CORSOrigins), middleware.Errors(log))
	r.NoRoute(wrap(func(*gin.Context) error { return apperr.NotFound("Page") }))
	r.NoMethod(wrap(func(*gin.Context) error {
		return &apperr.Error{Status: http.StatusMethodNotAllowed, Code: "method_not_allowed", Message: "Method not allowed"}
	}))

	r.GET("/health", h.Health)
	r.StaticFS("/swagger", docs.FS())

	api := r.Group("/api/v1")
	api.GET("/settings/public", wrap(h.publicSettings))
	api.POST("/auth/login", wrap(h.login))

	signedIn := api.Group("", middleware.Authenticate(authn))
	signedIn.POST("/auth/logout", wrap(h.logout))
	signedIn.GET("/auth/me", wrap(h.me))
	signedIn.PUT("/auth/me", wrap(h.updateMe))
	signedIn.POST("/auth/change-password", wrap(h.changePassword))

	admin := signedIn.Group("/admin", middleware.RequireRole(auth.RoleSuperAdmin))
	admin.GET("/dashboard", wrap(h.adminDashboard))
	admin.GET("/tenants", wrap(h.listTenants))
	admin.POST("/tenants", wrap(h.createTenant))
	admin.GET("/tenants/:id", wrap(h.getTenant))
	admin.PUT("/tenants/:id", wrap(h.updateTenant))
	admin.PATCH("/tenants/:id/status", wrap(h.setTenantStatus))
	admin.GET("/tenants/:id/support-view", wrap(h.supportView))
	admin.GET("/settings", wrap(h.getSettings))
	admin.PUT("/settings", wrap(h.updateSettings))
	admin.GET("/audit-logs", wrap(h.listAuditLogs))

	// Everything below belongs to one organization; super admins are refused.
	tenant := signedIn.Group("", middleware.RequireRole(auth.RoleOrgAdmin, auth.RoleProjectManager, auth.RoleTeamMember))
	orgAdmin := middleware.RequireRole(auth.RoleOrgAdmin)
	// Project managers can read the directory, because they pick project members from it.
	directory := middleware.RequireRole(auth.RoleOrgAdmin, auth.RoleProjectManager)

	tenant.GET("/dashboard", wrap(h.dashboard))
	tenant.GET("/organization", wrap(h.getOrganization))
	tenant.PUT("/organization", orgAdmin, wrap(h.updateOrganization))
	tenant.GET("/organization/permissions", orgAdmin, wrap(h.getPermissions))
	tenant.PUT("/organization/permissions", orgAdmin, wrap(h.updatePermissions))
	tenant.GET("/organization/support-access", orgAdmin, wrap(h.getSupportAccess))
	tenant.POST("/organization/support-access", orgAdmin, wrap(h.grantSupportAccess))
	tenant.DELETE("/organization/support-access", orgAdmin, wrap(h.revokeSupportAccess))

	tenant.GET("/users", directory, wrap(h.listUsers))
	tenant.POST("/users", orgAdmin, wrap(h.createUser))
	tenant.GET("/users/:id", directory, wrap(h.getUser))
	tenant.PUT("/users/:id", orgAdmin, wrap(h.updateUser))
	tenant.PATCH("/users/:id/status", orgAdmin, wrap(h.setUserStatus))
	tenant.POST("/users/:id/reset-password", orgAdmin, wrap(h.resetUserPassword))

	// Project and task rules depend on the record, so the services check them.
	tenant.GET("/projects", wrap(h.listProjects))
	tenant.POST("/projects", wrap(h.createProject))
	tenant.GET("/projects/:id", wrap(h.getProject))
	tenant.PUT("/projects/:id", wrap(h.updateProject))
	tenant.DELETE("/projects/:id", wrap(h.deleteProject))
	tenant.POST("/projects/:id/members", wrap(h.addMember))
	tenant.DELETE("/projects/:id/members/:userId", wrap(h.removeMember))

	tenant.GET("/tasks", wrap(h.listTasks))
	tenant.POST("/tasks", wrap(h.createTask))
	tenant.GET("/tasks/:id", wrap(h.getTask))
	tenant.PUT("/tasks/:id", wrap(h.updateTask))
	tenant.PATCH("/tasks/:id/status", wrap(h.setTaskStatus))
	tenant.DELETE("/tasks/:id", wrap(h.deleteTask))
	tenant.GET("/tasks/:id/comments", wrap(h.listComments))
	tenant.POST("/tasks/:id/comments", wrap(h.createComment))
	tenant.DELETE("/comments/:id", wrap(h.deleteComment))
	tenant.GET("/tasks/:id/attachments", wrap(h.listAttachments))
	tenant.POST("/tasks/:id/attachments", wrap(h.uploadAttachment))
	tenant.GET("/attachments/:id/download", wrap(h.downloadAttachment))
	tenant.DELETE("/attachments/:id", wrap(h.deleteAttachment))

	tenant.GET("/notifications", wrap(h.listNotifications))
	tenant.GET("/notifications/unread-count", wrap(h.unreadNotifications))
	tenant.PATCH("/notifications/:id/read", wrap(h.readNotification))
	tenant.POST("/notifications/read-all", wrap(h.readAllNotifications))
	tenant.GET("/audit-logs", wrap(h.listAuditLogs))
	return r, nil
}
