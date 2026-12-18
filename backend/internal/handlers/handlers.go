// Package handlers translates HTTP to service calls and back. It holds no
// business rules; those are in package services.
package handlers

import (
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/aurex/projectsphere/backend/internal/apperr"
	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/middleware"
	"github.com/aurex/projectsphere/backend/internal/repository"
	"github.com/aurex/projectsphere/backend/internal/services"
)

// Handler serves the API.
type Handler struct {
	svc     *services.Services
	limiter *middleware.Limiter
	ping    func(context.Context) error
}

// New builds a Handler. ping checks the database for the health endpoint.
func New(svc *services.Services, limiter *middleware.Limiter, ping func(context.Context) error) *Handler {
	return &Handler{svc: svc, limiter: limiter, ping: ping}
}

// Health reports whether the API can reach its database.
func (h *Handler) Health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	if err := h.ping(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable", "database": "down"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok", "database": "up"})
}

// --- Authentication and own account ---

func (h *Handler) publicSettings(c *gin.Context) error {
	s, err := h.svc.Platform.Settings(c.Request.Context())
	return reply(c, http.StatusOK, dto.PublicSettings{PlatformName: s.PlatformName, SupportEmail: s.SupportEmail, MaxUploadMB: s.MaxUploadMB}, err)
}

func (h *Handler) login(c *gin.Context) error {
	var in dto.LoginRequest
	if err := bind(c, &in); err != nil {
		return err
	}
	if !h.limiter.Allow(c.ClientIP() + "|" + strings.ToLower(in.Email)) {
		return apperr.TooMany("Too many sign-in attempts. Wait a minute and try again")
	}
	out, err := h.svc.Auth.Login(c.Request.Context(), in, c.ClientIP(), c.Request.UserAgent())
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) logout(c *gin.Context) error {
	return done(c, h.svc.Auth.Logout(c.Request.Context(), me(c)))
}

func (h *Handler) me(c *gin.Context) error {
	out, err := h.svc.Auth.Me(c.Request.Context(), me(c))
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) updateMe(c *gin.Context) error {
	var in dto.ProfileRequest
	if err := bind(c, &in); err != nil {
		return err
	}
	out, err := h.svc.Auth.UpdateProfile(c.Request.Context(), me(c), in)
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) changePassword(c *gin.Context) error {
	var in dto.ChangePasswordRequest
	if err := bind(c, &in); err != nil {
		return err
	}
	return done(c, h.svc.Auth.ChangePassword(c.Request.Context(), me(c), in))
}

// --- Platform administration ---

func (h *Handler) adminDashboard(c *gin.Context) error {
	out, err := h.svc.Platform.Dashboard(c.Request.Context())
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) listTenants(c *gin.Context) error {
	q := query{c: c}
	f := repository.TenantFilter{Search: q.text("search"), Status: q.oneOf("status", "active", "inactive"), Page: q.page("name", "status", "created_at")}
	if q.err != nil {
		return q.err
	}
	out, err := h.svc.Platform.Tenants(c.Request.Context(), f)
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) createTenant(c *gin.Context) error {
	var in dto.CreateTenantRequest
	if err := bind(c, &in); err != nil {
		return err
	}
	out, err := h.svc.Platform.CreateTenant(c.Request.Context(), me(c), in)
	return reply(c, http.StatusCreated, out, err)
}

func (h *Handler) getTenant(c *gin.Context) error {
	tid, err := id(c, "id")
	if err != nil {
		return err
	}
	out, err := h.svc.Platform.Tenant(c.Request.Context(), tid)
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) updateTenant(c *gin.Context) error {
	tid, err := id(c, "id")
	if err != nil {
		return err
	}
	var in dto.TenantRequest
	if err := bind(c, &in); err != nil {
		return err
	}
	out, err := h.svc.Platform.UpdateTenant(c.Request.Context(), me(c), tid, in)
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) setTenantStatus(c *gin.Context) error {
	tid, err := id(c, "id")
	if err != nil {
		return err
	}
	var in dto.StatusRequest
	if err := bind(c, &in); err != nil {
		return err
	}
	out, err := h.svc.Platform.SetTenantStatus(c.Request.Context(), me(c), tid, *in.Active)
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) supportView(c *gin.Context) error {
	tid, err := id(c, "id")
	if err != nil {
		return err
	}
	out, err := h.svc.Platform.SupportView(c.Request.Context(), me(c), tid)
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) getSettings(c *gin.Context) error {
	out, err := h.svc.Platform.Settings(c.Request.Context())
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) updateSettings(c *gin.Context) error {
	var in dto.SettingsRequest
	if err := bind(c, &in); err != nil {
		return err
	}
	out, err := h.svc.Platform.UpdateSettings(c.Request.Context(), me(c), in)
	return reply(c, http.StatusOK, out, err)
}

// --- Organization and users ---

func (h *Handler) getOrganization(c *gin.Context) error {
	out, err := h.svc.Organization.Get(c.Request.Context(), me(c))
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) updateOrganization(c *gin.Context) error {
	var in dto.TenantRequest
	if err := bind(c, &in); err != nil {
		return err
	}
	out, err := h.svc.Organization.Update(c.Request.Context(), me(c), in)
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) getPermissions(c *gin.Context) error {
	out, err := h.svc.Organization.Permissions(c.Request.Context())
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) updatePermissions(c *gin.Context) error {
	var in dto.PermissionsRequest
	if err := bind(c, &in); err != nil {
		return err
	}
	out, err := h.svc.Organization.UpdatePermissions(c.Request.Context(), me(c), in)
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) getSupportAccess(c *gin.Context) error {
	out, err := h.svc.Organization.SupportAccess(c.Request.Context())
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) grantSupportAccess(c *gin.Context) error {
	var in dto.SupportAccessRequest
	if err := bind(c, &in); err != nil {
		return err
	}
	out, err := h.svc.Organization.GrantSupport(c.Request.Context(), me(c), in)
	return reply(c, http.StatusCreated, out, err)
}

func (h *Handler) revokeSupportAccess(c *gin.Context) error {
	return done(c, h.svc.Organization.RevokeSupport(c.Request.Context(), me(c)))
}

func (h *Handler) listUsers(c *gin.Context) error {
	q := query{c: c}
	f := repository.UserFilter{Search: q.text("search"), Role: q.oneOf("role", "org_admin", "project_manager", "team_member"),
		Active: q.flag("active"), Page: q.page("name", "email", "role", "created_at", "last_login_at")}
	if f.Sort == "" {
		f.Desc = false // people are listed by name unless asked otherwise
	}
	if q.err != nil {
		return q.err
	}
	out, err := h.svc.Users.List(c.Request.Context(), f)
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) createUser(c *gin.Context) error {
	var in dto.CreateUserRequest
	if err := bind(c, &in); err != nil {
		return err
	}
	out, err := h.svc.Users.Create(c.Request.Context(), me(c), in)
	return reply(c, http.StatusCreated, out, err)
}

func (h *Handler) getUser(c *gin.Context) error {
	uid, err := id(c, "id")
	if err != nil {
		return err
	}
	out, err := h.svc.Users.Get(c.Request.Context(), uid)
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) updateUser(c *gin.Context) error {
	uid, err := id(c, "id")
	if err != nil {
		return err
	}
	var in dto.UserRequest
	if err := bind(c, &in); err != nil {
		return err
	}
	out, err := h.svc.Users.Update(c.Request.Context(), me(c), uid, in)
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) setUserStatus(c *gin.Context) error {
	uid, err := id(c, "id")
	if err != nil {
		return err
	}
	var in dto.StatusRequest
	if err := bind(c, &in); err != nil {
		return err
	}
	out, err := h.svc.Users.SetActive(c.Request.Context(), me(c), uid, *in.Active)
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) resetUserPassword(c *gin.Context) error {
	uid, err := id(c, "id")
	if err != nil {
		return err
	}
	var in dto.ResetPasswordRequest
	if err := bind(c, &in); err != nil {
		return err
	}
	return done(c, h.svc.Users.ResetPassword(c.Request.Context(), me(c), uid, in.Password))
}

// --- Projects ---

func (h *Handler) listProjects(c *gin.Context) error {
	q := query{c: c}
	f := repository.ProjectFilter{Search: q.text("search"),
		Status:    q.oneOf("status", "planning", "active", "on_hold", "completed", "cancelled"),
		Priority:  q.oneOf("priority", "low", "medium", "high", "critical"),
		ManagerID: q.uuid("manager_id"),
		Page:      q.page("name", "code", "status", "priority", "start_date", "end_date", "created_at")}
	if q.err != nil {
		return q.err
	}
	out, err := h.svc.Projects.List(c.Request.Context(), me(c), f)
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) createProject(c *gin.Context) error {
	var in dto.ProjectRequest
	if err := bind(c, &in); err != nil {
		return err
	}
	out, err := h.svc.Projects.Create(c.Request.Context(), me(c), in)
	return reply(c, http.StatusCreated, out, err)
}

func (h *Handler) getProject(c *gin.Context) error {
	pid, err := id(c, "id")
	if err != nil {
		return err
	}
	out, err := h.svc.Projects.Get(c.Request.Context(), me(c), pid)
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) updateProject(c *gin.Context) error {
	pid, err := id(c, "id")
	if err != nil {
		return err
	}
	var in dto.ProjectRequest
	if err := bind(c, &in); err != nil {
		return err
	}
	out, err := h.svc.Projects.Update(c.Request.Context(), me(c), pid, in)
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) deleteProject(c *gin.Context) error {
	pid, err := id(c, "id")
	if err != nil {
		return err
	}
	return done(c, h.svc.Projects.Delete(c.Request.Context(), me(c), pid))
}

func (h *Handler) addMember(c *gin.Context) error {
	pid, err := id(c, "id")
	if err != nil {
		return err
	}
	var in dto.MemberRequest
	if err := bind(c, &in); err != nil {
		return err
	}
	out, err := h.svc.Projects.AddMember(c.Request.Context(), me(c), pid, uuid.MustParse(in.UserID))
	return reply(c, http.StatusCreated, out, err)
}

func (h *Handler) removeMember(c *gin.Context) error {
	pid, err := id(c, "id")
	if err != nil {
		return err
	}
	uid, err := id(c, "userId")
	if err != nil {
		return err
	}
	return done(c, h.svc.Projects.RemoveMember(c.Request.Context(), me(c), pid, uid))
}

// --- Tasks ---

func (h *Handler) listTasks(c *gin.Context) error {
	q := query{c: c}
	f := repository.TaskFilter{Search: q.text("search"),
		Status:     q.oneOf("status", "todo", "in_progress", "in_review", "blocked", "done"),
		Priority:   q.oneOf("priority", "low", "medium", "high", "critical"),
		ProjectID:  q.uuid("project_id"),
		Unassigned: q.is("unassigned"), Overdue: q.is("overdue"),
		Page: q.page("title", "status", "priority", "due_date", "created_at", "updated_at")}
	if c.Query("assignee_id") == "me" {
		f.AssigneeID = me(c).UserID
	} else {
		f.AssigneeID = q.uuid("assignee_id")
	}
	if q.err != nil {
		return q.err
	}
	out, err := h.svc.Tasks.List(c.Request.Context(), me(c), f)
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) createTask(c *gin.Context) error {
	var in dto.CreateTaskRequest
	if err := bind(c, &in); err != nil {
		return err
	}
	out, err := h.svc.Tasks.Create(c.Request.Context(), me(c), in)
	return reply(c, http.StatusCreated, out, err)
}

func (h *Handler) getTask(c *gin.Context) error {
	tid, err := id(c, "id")
	if err != nil {
		return err
	}
	out, err := h.svc.Tasks.Get(c.Request.Context(), me(c), tid)
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) updateTask(c *gin.Context) error {
	tid, err := id(c, "id")
	if err != nil {
		return err
	}
	var in dto.TaskRequest
	if err := bind(c, &in); err != nil {
		return err
	}
	out, err := h.svc.Tasks.Update(c.Request.Context(), me(c), tid, in)
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) setTaskStatus(c *gin.Context) error {
	tid, err := id(c, "id")
	if err != nil {
		return err
	}
	var in dto.TaskStatusRequest
	if err := bind(c, &in); err != nil {
		return err
	}
	out, err := h.svc.Tasks.SetStatus(c.Request.Context(), me(c), tid, in.Status)
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) deleteTask(c *gin.Context) error {
	tid, err := id(c, "id")
	if err != nil {
		return err
	}
	return done(c, h.svc.Tasks.Delete(c.Request.Context(), me(c), tid))
}

// --- Comments and attachments ---

func (h *Handler) listComments(c *gin.Context) error {
	tid, err := id(c, "id")
	if err != nil {
		return err
	}
	q := query{c: c}
	page := q.page()
	if q.err != nil {
		return q.err
	}
	out, err := h.svc.Collaboration.Comments(c.Request.Context(), me(c), tid, page)
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) createComment(c *gin.Context) error {
	tid, err := id(c, "id")
	if err != nil {
		return err
	}
	var in dto.CommentRequest
	if err := bind(c, &in); err != nil {
		return err
	}
	out, err := h.svc.Collaboration.AddComment(c.Request.Context(), me(c), tid, in.Body)
	return reply(c, http.StatusCreated, out, err)
}

func (h *Handler) deleteComment(c *gin.Context) error {
	cid, err := id(c, "id")
	if err != nil {
		return err
	}
	return done(c, h.svc.Collaboration.DeleteComment(c.Request.Context(), me(c), cid))
}

func (h *Handler) listAttachments(c *gin.Context) error {
	tid, err := id(c, "id")
	if err != nil {
		return err
	}
	out, err := h.svc.Collaboration.Attachments(c.Request.Context(), me(c), tid)
	return reply(c, http.StatusOK, out, err)
}

// uploadAttachment streams the "file" part to storage without buffering it in memory.
func (h *Handler) uploadAttachment(c *gin.Context) error {
	tid, err := id(c, "id")
	if err != nil {
		return err
	}
	limit, err := h.svc.Collaboration.MayUpload(c.Request.Context(), me(c), tid)
	if err != nil {
		return err
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit+maxJSON)
	parts, err := c.Request.MultipartReader()
	if err != nil {
		return apperr.BadRequest("Send the file as multipart/form-data")
	}
	for {
		part, err := parts.NextPart()
		if errors.Is(err, io.EOF) {
			return apperr.Field("file", "Choose a file")
		}
		if err != nil {
			return apperr.BadRequest("The upload could not be read")
		}
		if part.FormName() == "file" && part.FileName() != "" {
			out, err := h.svc.Collaboration.Upload(c.Request.Context(), me(c), tid, part.FileName(), part)
			return reply(c, http.StatusCreated, out, err)
		}
	}
}

func (h *Handler) downloadAttachment(c *gin.Context) error {
	aid, err := id(c, "id")
	if err != nil {
		return err
	}
	a, f, err := h.svc.Collaboration.Download(c.Request.Context(), me(c), aid)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	c.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": a.FileName}))
	c.Header("Content-Length", strconv.FormatInt(a.SizeBytes, 10))
	c.Header("Content-Type", a.ContentType)
	c.Status(http.StatusOK)
	_, _ = io.Copy(c.Writer, f) // a broken connection cannot be reported to the client any more
	return nil
}

func (h *Handler) deleteAttachment(c *gin.Context) error {
	aid, err := id(c, "id")
	if err != nil {
		return err
	}
	return done(c, h.svc.Collaboration.DeleteAttachment(c.Request.Context(), me(c), aid))
}

// --- Notifications, history and dashboard ---

func (h *Handler) listNotifications(c *gin.Context) error {
	q := query{c: c}
	unread, page := q.is("unread"), q.page()
	if q.err != nil {
		return q.err
	}
	out, err := h.svc.Activity.Notifications(c.Request.Context(), me(c), unread, page)
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) unreadNotifications(c *gin.Context) error {
	n, err := h.svc.Activity.Unread(c.Request.Context(), me(c))
	return reply(c, http.StatusOK, gin.H{"unread": n}, err)
}

func (h *Handler) readNotification(c *gin.Context) error {
	nid, err := id(c, "id")
	if err != nil {
		return err
	}
	if nid == uuid.Nil {
		return apperr.NotFound("Notification")
	}
	return done(c, h.svc.Activity.MarkRead(c.Request.Context(), me(c), nid))
}

func (h *Handler) readAllNotifications(c *gin.Context) error {
	return done(c, h.svc.Activity.MarkRead(c.Request.Context(), me(c), uuid.Nil))
}

func (h *Handler) listAuditLogs(c *gin.Context) error {
	q := query{c: c}
	f := repository.AuditFilter{Search: q.text("search"), ActorID: q.uuid("actor_id"), From: q.date("from"), To: q.date("to"),
		EntityType: q.oneOf("entity_type", "tenant", "settings", "organization", "user", "project", "task", "comment", "attachment"),
		Page:       q.page("created_at")}
	if q.err != nil {
		return q.err
	}
	out, err := h.svc.Activity.AuditLogs(c.Request.Context(), me(c), f)
	return reply(c, http.StatusOK, out, err)
}

func (h *Handler) dashboard(c *gin.Context) error {
	out, err := h.svc.Activity.Dashboard(c.Request.Context(), me(c))
	return reply(c, http.StatusOK, out, err)
}
