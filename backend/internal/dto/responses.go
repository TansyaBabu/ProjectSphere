package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/internal/auth"
)

// List is one page of results.
type List[T any] struct {
	Items    []T `json:"items"`
	Total    int `json:"total"`
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
}

// Map converts a slice and never returns nil, so JSON lists are [] and not null.
func Map[A, B any](in []A, fn func(A) B) []B {
	out := make([]B, len(in))
	for i, v := range in {
		out[i] = fn(v)
	}
	return out
}

// UserRef is the short form of a user inside other records.
type UserRef struct {
	ID     uuid.UUID `json:"id"`
	Name   string    `json:"name"`
	Role   string    `json:"role"`
	Active bool      `json:"active"`
}

// NewUserRef converts a user, keeping nil.
func NewUserRef(u *ent.User) *UserRef {
	if u == nil {
		return nil
	}
	return &UserRef{ID: u.ID, Name: u.Name, Role: string(u.Role), Active: u.Active}
}

// User is an account without secrets.
type User struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	Email       string     `json:"email"`
	Role        string     `json:"role"`
	JobTitle    string     `json:"job_title"`
	Phone       string     `json:"phone"`
	Active      bool       `json:"active"`
	LastLoginAt *time.Time `json:"last_login_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

// NewUser converts a user.
func NewUser(u *ent.User) User {
	return User{u.ID, u.Name, u.Email, string(u.Role), u.JobTitle, u.Phone, u.Active, u.LastLoginAt, u.CreatedAt}
}

// Organization names the caller's own tenant.
type Organization struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Slug string    `json:"slug"`
}

// Me is the signed-in user with what they may do.
type Me struct {
	User
	Organization *Organization     `json:"organization"`
	Permissions  []auth.Permission `json:"permissions"`
}

// LoginResponse carries the token and where to go next.
type LoginResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	Redirect  string    `json:"redirect"`
	User      Me        `json:"user"`
}

// Tenant is an organization as the platform and its own admins see it.
type Tenant struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Slug         string    `json:"slug"`
	ContactName  string    `json:"contact_name"`
	ContactEmail string    `json:"contact_email"`
	ContactPhone string    `json:"contact_phone"`
	Address      string    `json:"address"`
	Website      string    `json:"website"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UserCount    *int      `json:"user_count,omitempty"`
	SupportOpen  *bool     `json:"support_open,omitempty"`
}

// NewTenant converts a tenant.
func NewTenant(t *ent.Tenant) Tenant {
	return Tenant{ID: t.ID, Name: t.Name, Slug: t.Slug, ContactName: t.ContactName, ContactEmail: t.ContactEmail,
		ContactPhone: t.ContactPhone, Address: t.Address, Website: t.Website, Status: string(t.Status), CreatedAt: t.CreatedAt}
}

// Settings are the platform settings.
type Settings struct {
	PlatformName string `json:"platform_name"`
	SupportEmail string `json:"support_email"`
	MaxUploadMB  int    `json:"max_upload_mb"`
	SessionHours int    `json:"session_hours"`
}

// PublicSettings are the settings the login page shows.
type PublicSettings struct {
	PlatformName string `json:"platform_name"`
	SupportEmail string `json:"support_email"`
	MaxUploadMB  int    `json:"max_upload_mb"`
}

// PlatformDashboard holds platform-wide totals. It never names tenant records.
type PlatformDashboard struct {
	Tenants         int     `json:"tenants"`
	ActiveTenants   int     `json:"active_tenants"`
	InactiveTenants int     `json:"inactive_tenants"`
	Users           int     `json:"users"`
	Projects        int     `json:"projects"`
	Tasks           int     `json:"tasks"`
	RecentActivity  []Audit `json:"recent_activity"`
}

// Permissions is the role matrix of a tenant.
type Permissions struct {
	Catalogue []auth.PermissionInfo               `json:"catalogue"`
	Roles     map[string]map[auth.Permission]bool `json:"roles"`
}

// SupportAccess describes the current grant, if any.
type SupportAccess struct {
	Active    bool       `json:"active"`
	Reason    string     `json:"reason,omitempty"`
	GrantedBy string     `json:"granted_by,omitempty"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// SupportView is the read-only view platform support gets under a grant.
type SupportView struct {
	Tenant         Tenant         `json:"tenant"`
	Access         SupportAccess  `json:"access"`
	ProjectsStatus map[string]int `json:"projects_by_status"`
	TasksStatus    map[string]int `json:"tasks_by_status"`
	Projects       []Project      `json:"projects"`
	Users          []User         `json:"users"`
}

// Project is a project with its progress.
type Project struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	Code        string     `json:"code"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	StartDate   *Date      `json:"start_date"`
	EndDate     *Date      `json:"end_date"`
	Manager     *UserRef   `json:"manager"`
	Members     []*UserRef `json:"members,omitempty"`
	MemberCount int        `json:"member_count"`
	TaskCount   int        `json:"task_count"`
	DoneCount   int        `json:"done_count"`
	Progress    int        `json:"progress"`
	CanManage   bool       `json:"can_manage"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// NewProject converts a project. Members are included when their users are loaded.
func NewProject(p *ent.Project, total, done int, canManage bool) Project {
	out := Project{ID: p.ID, Name: p.Name, Code: p.Code, Description: p.Description, Status: string(p.Status),
		Priority: string(p.Priority), StartDate: DateOf(p.StartDate), EndDate: DateOf(p.EndDate),
		Manager: NewUserRef(p.Edges.Manager), MemberCount: len(p.Edges.Members), TaskCount: total, DoneCount: done,
		CanManage: canManage, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt}
	if total > 0 {
		out.Progress = done * 100 / total
	}
	for _, m := range p.Edges.Members {
		if m.Edges.User != nil {
			out.Members = append(out.Members, NewUserRef(m.Edges.User))
		}
	}
	return out
}

// ProjectRef is the short form of a project inside a task.
type ProjectRef struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Code string    `json:"code"`
}

// Task is a task with its project and owner.
type Task struct {
	ID          uuid.UUID   `json:"id"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Status      string      `json:"status"`
	Priority    string      `json:"priority"`
	DueDate     *Date       `json:"due_date"`
	Overdue     bool        `json:"overdue"`
	CompletedAt *time.Time  `json:"completed_at"`
	Project     *ProjectRef `json:"project"`
	Assignee    *UserRef    `json:"assignee"`
	Creator     *UserRef    `json:"creator,omitempty"`
	CanEdit     bool        `json:"can_edit"`
	CanDelete   bool        `json:"can_delete"`
	CanMove     bool        `json:"can_move"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

// NewTask converts a task.
func NewTask(t *ent.Task, today time.Time) Task {
	out := Task{ID: t.ID, Title: t.Title, Description: t.Description, Status: string(t.Status), Priority: string(t.Priority),
		DueDate: DateOf(t.DueDate), CompletedAt: t.CompletedAt, Assignee: NewUserRef(t.Edges.Assignee),
		Creator: NewUserRef(t.Edges.Creator), CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt,
		Overdue: t.DueDate != nil && t.DueDate.Before(today) && t.Status != "done"}
	if p := t.Edges.Project; p != nil {
		out.Project = &ProjectRef{p.ID, p.Name, p.Code}
	}
	return out
}

// Comment is a message on a task.
type Comment struct {
	ID        uuid.UUID `json:"id"`
	Body      string    `json:"body"`
	Author    *UserRef  `json:"author"`
	CanDelete bool      `json:"can_delete"`
	CreatedAt time.Time `json:"created_at"`
}

// Attachment is file metadata. Where the file is stored is never exposed.
type Attachment struct {
	ID          uuid.UUID `json:"id"`
	FileName    string    `json:"file_name"`
	ContentType string    `json:"content_type"`
	SizeBytes   int64     `json:"size_bytes"`
	SHA256      string    `json:"sha256"`
	Uploader    *UserRef  `json:"uploader"`
	CanDelete   bool      `json:"can_delete"`
	CreatedAt   time.Time `json:"created_at"`
}

// Notification is an in-app alert.
type Notification struct {
	ID        uuid.UUID  `json:"id"`
	Kind      string     `json:"kind"`
	Message   string     `json:"message"`
	ProjectID *uuid.UUID `json:"project_id"`
	TaskID    *uuid.UUID `json:"task_id"`
	ReadAt    *time.Time `json:"read_at"`
	CreatedAt time.Time  `json:"created_at"`
}

// NewNotification converts a notification.
func NewNotification(n *ent.Notification) Notification {
	return Notification{n.ID, n.Kind, n.Message, n.ProjectID, n.TaskID, n.ReadAt, n.CreatedAt}
}

// Audit is one event of the activity history.
type Audit struct {
	ID         uuid.UUID  `json:"id"`
	ActorName  string     `json:"actor_name"`
	Action     string     `json:"action"`
	EntityType string     `json:"entity_type"`
	EntityID   *uuid.UUID `json:"entity_id"`
	ProjectID  *uuid.UUID `json:"project_id"`
	Summary    string     `json:"summary"`
	IP         string     `json:"ip,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

// NewAudit converts an event.
func NewAudit(a *ent.AuditLog) Audit {
	return Audit{a.ID, a.ActorName, a.Action, a.EntityType, a.EntityID, a.ProjectID, a.Summary, a.IP, a.CreatedAt}
}

// Dashboard is the tenant dashboard, limited to what the caller may see.
type Dashboard struct {
	Projects         int            `json:"projects"`
	Tasks            int            `json:"tasks"`
	CompletedTasks   int            `json:"completed_tasks"`
	OverdueTasks     int            `json:"overdue_tasks"`
	MyOpenTasks      int            `json:"my_open_tasks"`
	ProjectsByStatus map[string]int `json:"projects_by_status"`
	TasksByStatus    map[string]int `json:"tasks_by_status"`
	ProjectProgress  []Project      `json:"project_progress"`
	Overdue          []Task         `json:"overdue"`
	RecentActivity   []Audit        `json:"recent_activity"`
}
