package auth

import "github.com/google/uuid"

// Role names, as stored in the users table.
const (
	RoleSuperAdmin     = "super_admin"
	RoleOrgAdmin       = "org_admin"
	RoleProjectManager = "project_manager"
	RoleTeamMember     = "team_member"
)

// Permission is a single right that an organization admin can give to a role.
type Permission string

// Permissions that can be configured per tenant.
const (
	ProjectCreate    Permission = "project.create"
	ProjectEdit      Permission = "project.edit"
	ProjectDelete    Permission = "project.delete"
	MemberManage     Permission = "project.members"
	TaskCreate       Permission = "task.create"
	TaskEdit         Permission = "task.edit"
	TaskDelete       Permission = "task.delete"
	TaskViewAll      Permission = "task.view_all"
	CommentCreate    Permission = "comment.create"
	AttachmentUpload Permission = "attachment.upload"
	AuditView        Permission = "audit.view"
)

// PermissionInfo describes a permission for the settings page.
type PermissionInfo struct {
	Key         Permission `json:"key"`
	Label       string     `json:"label"`
	Description string     `json:"description"`
}

// Catalogue lists every configurable permission in display order.
var Catalogue = []PermissionInfo{
	{ProjectCreate, "Create projects", "Start a new project and become its manager"},
	{ProjectEdit, "Edit projects", "Change details, dates, priority and status"},
	{ProjectDelete, "Delete projects", "Remove a project with its tasks and files"},
	{MemberManage, "Manage project members", "Add and remove people on a project"},
	{TaskCreate, "Create tasks", "Add tasks and assign them"},
	{TaskEdit, "Edit tasks", "Change details, owner, priority and due date"},
	{TaskDelete, "Delete tasks", "Remove tasks with their comments and files"},
	{TaskViewAll, "View all project tasks", "See every task in own projects, not only assigned ones"},
	{CommentCreate, "Comment on tasks", "Join the discussion on visible tasks"},
	{AttachmentUpload, "Upload files", "Attach deliverables to visible tasks"},
	{AuditView, "View activity history", "Read the audit log of own projects"},
}

var defaults = map[string]map[Permission]bool{
	RoleProjectManager: {
		ProjectCreate: true, ProjectEdit: true, ProjectDelete: true, MemberManage: true,
		TaskCreate: true, TaskEdit: true, TaskDelete: true, TaskViewAll: true,
		CommentCreate: true, AttachmentUpload: true, AuditView: true,
	},
	RoleTeamMember: {CommentCreate: true, AttachmentUpload: true},
}

// KnownPermission reports whether p is in the catalogue.
func KnownPermission(p Permission) bool {
	for _, info := range Catalogue {
		if info.Key == p {
			return true
		}
	}
	return false
}

// DefaultPermissions returns a fresh copy of what a role may do before any change.
// Organization admins always hold every permission; super admins hold none of
// these, because they do not work inside tenants.
func DefaultPermissions(role string) map[Permission]bool {
	out := make(map[Permission]bool, len(Catalogue))
	for _, info := range Catalogue {
		out[info.Key] = role == RoleOrgAdmin || defaults[role][info.Key]
	}
	return out
}

// Principal is the authenticated user. It is built from the database on every
// request, never from request input or from claims alone.
type Principal struct {
	UserID      uuid.UUID
	TenantID    uuid.UUID // uuid.Nil for super admins
	SessionID   uuid.UUID
	Role        string
	Name        string
	Email       string
	Permissions map[Permission]bool
	IP          string
}

// Can reports whether the principal holds a permission.
func (p Principal) Can(perm Permission) bool { return p.Permissions[perm] }

// IsOrgAdmin reports whether the principal administers their organization.
func (p Principal) IsOrgAdmin() bool { return p.Role == RoleOrgAdmin }

// IsPlatform reports whether the principal is a super admin.
func (p Principal) IsPlatform() bool { return p.Role == RoleSuperAdmin }
