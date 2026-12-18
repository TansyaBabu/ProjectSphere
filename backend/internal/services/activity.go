package services

import (
	"context"

	"github.com/google/uuid"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/internal/apperr"
	"github.com/aurex/projectsphere/backend/internal/auth"
	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/repository"
)

// ActivityService covers notifications, the audit log and the tenant dashboard.
type ActivityService struct {
	base
	projects *ProjectService
}

// Notifications lists the caller's alerts.
func (s *ActivityService) Notifications(ctx context.Context, p auth.Principal, unread bool, page repository.Page) (dto.List[dto.Notification], error) {
	rows, total, err := s.store.Notifications.List(ctx, p.UserID, unread, page)
	return dto.List[dto.Notification]{Items: dto.Map(rows, dto.NewNotification), Total: total, Page: page.Number, PageSize: page.Size}, err
}

// Unread counts the caller's unread alerts.
func (s *ActivityService) Unread(ctx context.Context, p auth.Principal) (int, error) {
	return s.store.Notifications.Unread(ctx, p.UserID)
}

// MarkRead marks one of the caller's alerts as read, or all with uuid.Nil.
func (s *ActivityService) MarkRead(ctx context.Context, p auth.Principal, id uuid.UUID) error {
	n, err := s.store.Notifications.MarkRead(ctx, p.UserID, id)
	if err == nil && n == 0 && id != uuid.Nil {
		return apperr.NotFound("Notification")
	}
	return err
}

// AuditLogs lists history the caller may read: everything in scope for admins,
// own projects for others who hold the permission.
func (s *ActivityService) AuditLogs(ctx context.Context, p auth.Principal, f repository.AuditFilter) (dto.List[dto.Audit], error) {
	out := dto.List[dto.Audit]{Items: []dto.Audit{}, Page: f.Number, PageSize: f.Size}
	if !p.IsPlatform() && !p.IsOrgAdmin() {
		if !p.Can(auth.AuditView) {
			return out, apperr.Forbidden("You do not have permission to view the activity history")
		}
		ids, err := s.store.Projects.VisibleIDs(ctx, viewer(p))
		if err != nil {
			return out, err
		}
		f.Projects = append([]uuid.UUID{}, ids...)
	}
	rows, total, err := s.store.Audit.List(ctx, f)
	out.Items, out.Total = dto.Map(rows, dto.NewAudit), total
	if !p.IsPlatform() && !p.IsOrgAdmin() {
		for i := range out.Items {
			out.Items[i].IP = "" // network addresses are for admins only
		}
	}
	return out, err
}

// Dashboard builds the tenant dashboard from what the caller can see.
func (s *ActivityService) Dashboard(ctx context.Context, p auth.Principal) (dto.Dashboard, error) {
	var out dto.Dashboard
	v := viewer(p)
	var err error
	if out.ProjectsByStatus, err = s.store.Projects.CountByStatus(ctx, v); err != nil {
		return out, err
	}
	if out.TasksByStatus, err = s.store.Tasks.CountByStatus(ctx, v); err != nil {
		return out, err
	}
	for _, n := range out.ProjectsByStatus {
		out.Projects += n
	}
	for _, n := range out.TasksByStatus {
		out.Tasks += n
	}
	out.CompletedTasks = out.TasksByStatus["done"]
	if out.OverdueTasks, err = s.store.Tasks.CountOverdue(ctx, v, Today()); err != nil {
		return out, err
	}
	if out.MyOpenTasks, err = s.store.Tasks.CountOpenFor(ctx, p.UserID, uuid.Nil); err != nil {
		return out, err
	}
	progress, err := s.projects.List(ctx, p, repository.ProjectFilter{Status: "active", Page: repository.Page{Number: 1, Size: 6, Sort: "end_date"}})
	if err != nil {
		return out, err
	}
	out.ProjectProgress = progress.Items
	late, _, err := s.store.Tasks.List(ctx, v, repository.TaskFilter{Overdue: true, Today: Today(), Page: repository.Page{Number: 1, Size: 6, Sort: "due_date"}})
	if err != nil {
		return out, err
	}
	out.Overdue = dto.Map(late, func(t *ent.Task) dto.Task { return newTask(p, t) })
	out.RecentActivity = []dto.Audit{}
	if p.IsOrgAdmin() || p.Can(auth.AuditView) {
		logs, err := s.AuditLogs(ctx, p, repository.AuditFilter{Page: repository.Page{Number: 1, Size: 8, Desc: true}})
		if err != nil {
			return out, err
		}
		out.RecentActivity = logs.Items
	}
	return out, nil
}
