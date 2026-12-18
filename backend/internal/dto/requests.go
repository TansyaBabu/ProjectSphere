// Package dto defines the JSON bodies of the API and how they are validated.
package dto

import (
	"strings"
	"time"
)

// Date is a calendar day, written as YYYY-MM-DD in JSON.
type Date struct{ time.Time }

const dateLayout = "2006-01-02"

// MarshalJSON writes YYYY-MM-DD.
func (d Date) MarshalJSON() ([]byte, error) { return []byte(`"` + d.Format(dateLayout) + `"`), nil }

// UnmarshalJSON reads YYYY-MM-DD.
func (d *Date) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if s == "null" {
		return nil
	}
	t, err := time.Parse(dateLayout, s)
	if err != nil {
		return &DateError{}
	}
	d.Time = t
	return nil
}

// DateError marks a malformed date.
type DateError struct{}

func (*DateError) Error() string { return "dates must be valid and look like 2026-01-31" }

// Ptr returns the time, or nil for a nil date.
func (d *Date) Ptr() *time.Time {
	if d == nil || d.IsZero() {
		return nil
	}
	return &d.Time
}

// DateOf converts a nullable time.
func DateOf(t *time.Time) *Date {
	if t == nil {
		return nil
	}
	return &Date{*t}
}

// LoginRequest signs a user in. There is deliberately no tenant field.
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email,max=254"`
	Password string `json:"password" binding:"required,max=200" trim:"no"`
}

// ProfileRequest edits the caller's own profile.
type ProfileRequest struct {
	Name     string `json:"name" binding:"required,max=120"`
	JobTitle string `json:"job_title" binding:"max=120"`
	Phone    string `json:"phone" binding:"omitempty,max=30,phone"`
}

// ChangePasswordRequest replaces the caller's password.
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required,max=200" trim:"no"`
	NewPassword     string `json:"new_password" binding:"required,password" trim:"no"`
}

// ResetPasswordRequest lets an organization admin set a new password.
type ResetPasswordRequest struct {
	Password string `json:"password" binding:"required,password" trim:"no"`
}

// TenantRequest edits an organization.
type TenantRequest struct {
	Name         string `json:"name" binding:"required,max=120"`
	ContactName  string `json:"contact_name" binding:"required,max=120"`
	ContactEmail string `json:"contact_email" binding:"required,email,max=254"`
	ContactPhone string `json:"contact_phone" binding:"omitempty,max=30,phone"`
	Address      string `json:"address" binding:"max=300"`
	Website      string `json:"website" binding:"omitempty,max=200,http_url"`
}

// CreateTenantRequest registers an organization with its first admin.
type CreateTenantRequest struct {
	TenantRequest
	Slug          string `json:"slug" binding:"omitempty,min=2,max=60,slug"`
	AdminName     string `json:"admin_name" binding:"required,max=120"`
	AdminEmail    string `json:"admin_email" binding:"required,email,max=254"`
	AdminPassword string `json:"admin_password" binding:"required,password" trim:"no"`
}

// StatusRequest activates or deactivates an account.
type StatusRequest struct {
	Active *bool `json:"active" binding:"required"`
}

// SettingsRequest edits the platform settings.
type SettingsRequest struct {
	PlatformName string `json:"platform_name" binding:"required,max=60"`
	SupportEmail string `json:"support_email" binding:"required,email,max=254"`
	MaxUploadMB  int    `json:"max_upload_mb" binding:"required,min=1,max=50"`
	SessionHours int    `json:"session_hours" binding:"required,min=1,max=72"`
}

// UserRequest edits a user of the organization.
type UserRequest struct {
	Name     string `json:"name" binding:"required,max=120"`
	Email    string `json:"email" binding:"required,email,max=254"`
	Role     string `json:"role" binding:"required,oneof=org_admin project_manager team_member"`
	JobTitle string `json:"job_title" binding:"max=120"`
	Phone    string `json:"phone" binding:"omitempty,max=30,phone"`
}

// CreateUserRequest adds a user with a first password.
type CreateUserRequest struct {
	UserRequest
	Password string `json:"password" binding:"required,password" trim:"no"`
}

// PermissionsRequest sets the rights of the configurable roles.
type PermissionsRequest struct {
	Roles map[string]map[string]bool `json:"roles" binding:"required"`
}

// SupportAccessRequest authorizes platform support for a limited time.
type SupportAccessRequest struct {
	Reason string `json:"reason" binding:"required,min=5,max=300"`
	Hours  int    `json:"hours" binding:"required,min=1,max=72"`
}

// ProjectRequest creates or edits a project.
type ProjectRequest struct {
	Name        string `json:"name" binding:"required,max=150"`
	Code        string `json:"code" binding:"required,min=2,max=12,projectcode"`
	Description string `json:"description" binding:"max=4000"`
	Status      string `json:"status" binding:"required,oneof=planning active on_hold completed cancelled"`
	Priority    string `json:"priority" binding:"required,oneof=low medium high critical"`
	StartDate   *Date  `json:"start_date"`
	EndDate     *Date  `json:"end_date"`
	ManagerID   string `json:"manager_id" binding:"omitempty,uuid"`
}

// MemberRequest adds a person to a project.
type MemberRequest struct {
	UserID string `json:"user_id" binding:"required,uuid"`
}

// TaskRequest edits a task.
type TaskRequest struct {
	Title       string  `json:"title" binding:"required,max=200"`
	Description string  `json:"description" binding:"max=8000"`
	Status      string  `json:"status" binding:"required,oneof=todo in_progress in_review blocked done"`
	Priority    string  `json:"priority" binding:"required,oneof=low medium high critical"`
	DueDate     *Date   `json:"due_date"`
	AssigneeID  *string `json:"assignee_id" binding:"omitempty,uuid"`
}

// CreateTaskRequest adds a task to a project.
type CreateTaskRequest struct {
	ProjectID string `json:"project_id" binding:"required,uuid"`
	TaskRequest
}

// TaskStatusRequest moves a task.
type TaskStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=todo in_progress in_review blocked done"`
}

// CommentRequest adds a comment.
type CommentRequest struct {
	Body string `json:"body" binding:"required,max=4000"`
}
